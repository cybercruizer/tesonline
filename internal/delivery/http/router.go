package http

import (
	"tesonline/internal/config"
	"tesonline/internal/delivery/http/handler"
	"tesonline/internal/delivery/http/middleware"
	"tesonline/internal/domain"
	"tesonline/internal/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

type Handlers struct {
	Auth             *handler.AuthHandler
	User             *handler.UserHandler
	Jurusan          *handler.JurusanHandler
	Kelas            *handler.KelasHandler
	Mapel            *handler.MapelHandler
	Ruang            *handler.RuangHandler
	Import           *handler.SiswaImportHandler
	BankSoal         *handler.BankSoalHandler
	Soal             *handler.SoalHandler
	Exam             *handler.ExamHandler
	Upload           *handler.UploadHandler
	Proctor          *handler.ProctorHandler
	ProctorHub       *ProctorHub
	ProctorWebsocket fiber.Handler
}

func SetupRouter(cfg *config.Config, handlers *Handlers) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      cfg.AppName,
		ServerHeader: "TesOnline-Backend",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return response.Error(c, code, err.Error(), nil)
		},
	})

	// Global Middlewares
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, PATCH, OPTIONS",
	}))

	// Serve Static Uploads
	uploadDir := cfg.UploadDir
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	app.Static("/uploads", uploadDir)

	// Health Check
	app.Get("/health", func(c *fiber.Ctx) error {
		return response.Success(c, fiber.StatusOK, "TesOnline API is healthy", fiber.Map{
			"app": cfg.AppName,
			"env": cfg.AppEnv,
			"db":  cfg.DBDriver,
		})
	})

	api := app.Group("/api/v1")

	// Auth Routes (Public & Protected)
	authGroup := api.Group("/auth")
	authGroup.Post("/login", handlers.Auth.Login)
	authGroup.Post("/refresh", handlers.Auth.Refresh)

	// Auth Required Middleware
	authRequired := middleware.AuthMiddleware(cfg.JWTSecret)
	authGroup.Get("/me", authRequired, handlers.Auth.Me)

	// Student exam routes precede the general /siswa/:id routes.
	siswaUjianGroup := api.Group("/siswa/ujian", authRequired, middleware.RequireRoles(domain.RoleSiswa))
	siswaUjianGroup.Get("/", handlers.Exam.StudentEvents)
	siswaUjianGroup.Post("/:id/mulai", handlers.Exam.Start)
	siswaUjianGroup.Post("/:id/jawab", handlers.Exam.SaveAnswer)
	siswaUjianGroup.Post("/:id/submit", handlers.Exam.Submit)
	siswaUjianGroup.Get("/:id/hasil", handlers.Exam.StudentResult)

	// Exam events and teacher grading.
	ujianGroup := api.Group("/ujian", authRequired, middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru))
	ujianGroup.Get("/", handlers.Exam.GetAll)
	ujianGroup.Post("/", handlers.Exam.Create)
	ujianGroup.Get("/:id", handlers.Exam.GetByID)
	ujianGroup.Put("/:id", handlers.Exam.Update)
	ujianGroup.Delete("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.Exam.Delete)
	ujianGroup.Post("/:id/activate", handlers.Exam.Activate)
	ujianGroup.Get("/:id/peserta", handlers.Exam.ListParticipants)
	ujianGroup.Get("/:id/hasil", handlers.Exam.Results)
	ujianGroup.Post("/:id/peserta/:pid/nilai", handlers.Exam.GradeEssay)

	// Proctor dashboard and controls.
	proctorGroup := api.Group("/ujian/:id/pengawas", authRequired,
		middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru))
	proctorGroup.Get("/", handlers.Proctor.Dashboard(handlers.ProctorHub))
	proctorGroup.Get("/ruang", handlers.Proctor.Rooms)
	proctorGroup.Get("/pelanggaran", handlers.Proctor.Violations)
	proctorGroup.Post("/peserta/:pid/blokir", handlers.Proctor.Block(handlers.ProctorHub))
	proctorGroup.Post("/peserta/:pid/buka-blokir", handlers.Proctor.Unblock(handlers.ProctorHub))
	proctorGroup.Post("/peserta/:pid/perpanjang-waktu", handlers.Proctor.ExtendTime(handlers.ProctorHub))
	proctorGroup.Post("/perpanjang-waktu", handlers.Proctor.ExtendTime(handlers.ProctorHub))
	proctorGroup.Post("/peserta/:pid/force-submit", handlers.Proctor.ForceSubmit(handlers.ProctorHub))
	proctorGroup.Post("/force-submit", handlers.Proctor.ForceSubmit(handlers.ProctorHub))

	api.Get("/ws/exam/:eventID", websocketAuth(cfg.JWTSecret), handlers.ProctorWebsocket)

	// User Routes (Protected: Admin & Guru)
	userGroup := api.Group("/users", authRequired)
	userGroup.Post("/", middleware.RequireRoles(domain.RoleAdmin), handlers.User.Create)
	userGroup.Get("/", middleware.RequireRoles(domain.RoleAdmin), handlers.User.GetAll)
	userGroup.Get("/guru", middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru), handlers.User.GetGurus)
	userGroup.Get("/siswa", middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru), handlers.User.GetSiswas)
	userGroup.Get("/:id", middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru), handlers.User.GetByID)
	userGroup.Put("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.User.Update)
	userGroup.Delete("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.User.Delete)

	// Guru Routes Alias
	guruGroup := api.Group("/guru", authRequired, middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru))
	guruGroup.Get("/", handlers.User.GetGurus)
	guruGroup.Post("/", middleware.RequireRoles(domain.RoleAdmin), handlers.User.Create)
	guruGroup.Get("/:id", handlers.User.GetByID)
	guruGroup.Put("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.User.Update)
	guruGroup.Delete("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.User.Delete)

	// Siswa Routes Alias + CSV Import
	siswaGroup := api.Group("/siswa", authRequired, middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru))
	siswaGroup.Get("/", handlers.User.GetSiswas)
	siswaGroup.Post("/", middleware.RequireRoles(domain.RoleAdmin), handlers.User.Create)
	siswaGroup.Post("/import", middleware.RequireRoles(domain.RoleAdmin), handlers.Import.ImportCSV)
	siswaGroup.Get("/:id", handlers.User.GetByID)
	siswaGroup.Put("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.User.Update)
	siswaGroup.Delete("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.User.Delete)

	// Jurusan Routes
	jurusanGroup := api.Group("/jurusan", authRequired)
	jurusanGroup.Get("/", middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru), handlers.Jurusan.GetAll)
	jurusanGroup.Post("/", middleware.RequireRoles(domain.RoleAdmin), handlers.Jurusan.Create)
	jurusanGroup.Get("/:id", middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru), handlers.Jurusan.GetByID)
	jurusanGroup.Put("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.Jurusan.Update)
	jurusanGroup.Delete("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.Jurusan.Delete)

	// Kelas Routes
	kelasGroup := api.Group("/kelas", authRequired)
	kelasGroup.Get("/", middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru), handlers.Kelas.GetAll)
	kelasGroup.Post("/", middleware.RequireRoles(domain.RoleAdmin), handlers.Kelas.Create)
	kelasGroup.Get("/:id", middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru), handlers.Kelas.GetByID)
	kelasGroup.Put("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.Kelas.Update)
	kelasGroup.Delete("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.Kelas.Delete)

	// Mapel Routes
	mapelGroup := api.Group("/mapel", authRequired)
	mapelGroup.Get("/", middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru), handlers.Mapel.GetAll)
	mapelGroup.Post("/", middleware.RequireRoles(domain.RoleAdmin), handlers.Mapel.Create)
	mapelGroup.Get("/:id", middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru), handlers.Mapel.GetByID)
	mapelGroup.Put("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.Mapel.Update)
	mapelGroup.Delete("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.Mapel.Delete)

	// Ruang Ujian Routes
	ruangGroup := api.Group("/ruang", authRequired)
	ruangGroup.Get("/", middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru), handlers.Ruang.GetAll)
	ruangGroup.Post("/", middleware.RequireRoles(domain.RoleAdmin), handlers.Ruang.Create)
	ruangGroup.Get("/:id", middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru), handlers.Ruang.GetByID)
	ruangGroup.Put("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.Ruang.Update)
	ruangGroup.Delete("/:id", middleware.RequireRoles(domain.RoleAdmin), handlers.Ruang.Delete)

	// Bank Soal & Soal Routes (Admin & Guru)
	bankSoalGroup := api.Group("/bank-soal", authRequired, middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru))
	bankSoalGroup.Get("/", handlers.BankSoal.GetAll)
	bankSoalGroup.Post("/", handlers.BankSoal.Create)
	bankSoalGroup.Get("/:id", handlers.BankSoal.GetByID)
	bankSoalGroup.Put("/:id", handlers.BankSoal.Update)
	bankSoalGroup.Delete("/:id", handlers.BankSoal.Delete)

	// Soal in Bank Soal
	bankSoalGroup.Get("/:id/soal", handlers.Soal.GetAll)
	bankSoalGroup.Post("/:id/soal", handlers.Soal.Create)
	bankSoalGroup.Get("/:id/soal/:soalId", handlers.Soal.GetByID)
	bankSoalGroup.Put("/:id/soal/:soalId", handlers.Soal.Update)
	bankSoalGroup.Delete("/:id/soal/:soalId", handlers.Soal.Delete)
	bankSoalGroup.Post("/:id/soal/import", handlers.Soal.Import)

	// Direct Soal Access Routes
	soalGroup := api.Group("/soal", authRequired, middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru))
	soalGroup.Get("/:id", handlers.Soal.GetByID)
	soalGroup.Put("/:id", handlers.Soal.Update)
	soalGroup.Delete("/:id", handlers.Soal.Delete)

	// Media Upload Route
	uploadGroup := api.Group("/upload", authRequired, middleware.RequireRoles(domain.RoleAdmin, domain.RoleGuru))
	uploadGroup.Post("/", handlers.Upload.UploadMedia)

	return app
}
