package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tesonline/internal/config"
	"tesonline/internal/delivery/http"
	"tesonline/internal/delivery/http/handler"
	gormRepo "tesonline/internal/repository/gorm"
	"tesonline/internal/usecase"
)

func main() {
	// Structured logging with slog
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	migrateOnly := flag.Bool("migrate", false, "Run database migrations only and exit")
	flag.Parse()

	slog.Info("Starting TesOnline Application...")

	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Initialize Database Connection (Multi-DB: SQLite / MariaDB / PostgreSQL)
	db, err := config.InitDB(cfg)
	if err != nil {
		slog.Error("Database connection failed", "error", err)
		os.Exit(1)
	}

	// 3. Run AutoMigrate & Seeding
	if err := config.AutoMigrate(db); err != nil {
		slog.Error("Database migration failed", "error", err)
		os.Exit(1)
	}

	if *migrateOnly {
		slog.Info("Migration finished successfully. Exiting.")
		return
	}

	// 4. Initialize Dependency Injection (Clean Architecture)
	userRepo := gormRepo.NewUserRepository(db)
	jurusanRepo := gormRepo.NewJurusanRepository(db)
	kelasRepo := gormRepo.NewKelasRepository(db)
	mapelRepo := gormRepo.NewMapelRepository(db)
	ruangRepo := gormRepo.NewRuangRepository(db)
	bankSoalRepo := gormRepo.NewBankSoalRepository(db)
	soalRepo := gormRepo.NewSoalRepository(db)
	examRepo := gormRepo.NewExamRepository(db)

	authUsecase := usecase.NewAuthUsecase(userRepo, cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL)
	userUsecase := usecase.NewUserUsecase(userRepo)
	jurusanUsecase := usecase.NewJurusanUsecase(jurusanRepo)
	kelasUsecase := usecase.NewKelasUsecase(kelasRepo, jurusanRepo)
	mapelUsecase := usecase.NewMapelUsecase(mapelRepo)
	ruangUsecase := usecase.NewRuangUsecase(ruangRepo)
	siswaImportUsecase := usecase.NewSiswaImportUsecase(userRepo, kelasRepo, jurusanRepo)
	bankSoalUsecase := usecase.NewBankSoalUsecase(bankSoalRepo, mapelRepo)
	soalUsecase := usecase.NewSoalUsecase(soalRepo, bankSoalRepo)
	soalImportUsecase := usecase.NewSoalImportUsecase(soalUsecase, bankSoalRepo)
	examUsecase := usecase.NewExamUsecase(examRepo)
	proctorRepo := gormRepo.NewProctorRepository(db)
	proctorUsecase := usecase.NewProctorUsecase(examUsecase, proctorRepo)
	proctorHub := http.NewProctorHub()
	proctorHandler := handler.NewProctorHandler(proctorUsecase)

	handlers := &http.Handlers{
		Auth:             handler.NewAuthHandler(authUsecase),
		User:             handler.NewUserHandler(userUsecase),
		Jurusan:          handler.NewJurusanHandler(jurusanUsecase),
		Kelas:            handler.NewKelasHandler(kelasUsecase),
		Mapel:            handler.NewMapelHandler(mapelUsecase),
		Ruang:            handler.NewRuangHandler(ruangUsecase),
		Import:           handler.NewSiswaImportHandler(siswaImportUsecase),
		BankSoal:         handler.NewBankSoalHandler(bankSoalUsecase),
		Soal:             handler.NewSoalHandler(soalUsecase, soalImportUsecase),
		Exam:             handler.NewExamHandler(examUsecase),
		Upload:           handler.NewUploadHandler(cfg),
		Proctor:          proctorHandler,
		ProctorHub:       proctorHub,
		ProctorWebsocket: http.NewProctorWebsocketHandler(proctorHub, proctorUsecase),
	}

	// 5. Setup HTTP Router & Middlewares
	app := http.SetupRouter(cfg, handlers)

	// 6. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%s", cfg.AppPort)
		slog.Info("Server listening on port", "port", cfg.AppPort, "url", fmt.Sprintf("http://localhost:%s", cfg.AppPort))
		if err := app.Listen(addr); err != nil {
			slog.Info("Server stopped", "info", err.Error())
		}
	}()

	<-quit
	slog.Info("Gracefully shutting down server...")
	proctorHub.Shutdown()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	slog.Info("Server exited cleanly.")
}
