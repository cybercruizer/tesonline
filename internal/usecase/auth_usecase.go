package usecase

import (
	"context"
	"errors"
	"time"

	"tesonline/internal/domain"
	"tesonline/internal/pkg/hash"
	"tesonline/internal/pkg/jwt"
	repo "tesonline/internal/repository/gorm"
)

var (
	ErrInvalidCredentials = errors.New("username atau password salah")
	ErrUserInactive       = errors.New("akun dinonaktifkan")
	ErrUserNotFound       = errors.New("pengguna tidak ditemukan")
)

type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	User      *domain.User   `json:"user"`
	TokenPair *jwt.TokenPair `json:"tokens"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type AuthUsecase interface {
	Login(ctx context.Context, req LoginRequest) (*LoginResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*jwt.TokenPair, error)
	GetMe(ctx context.Context, userID string) (*domain.User, error)
}

type authUsecase struct {
	userRepo   repo.UserRepository
	jwtSecret  string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewAuthUsecase(userRepo repo.UserRepository, jwtSecret string, accessTTL, refreshTTL time.Duration) AuthUsecase {
	return &authUsecase{
		userRepo:   userRepo,
		jwtSecret:  jwtSecret,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

func (u *authUsecase) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	user, err := u.userRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, ErrUserInactive
	}

	if !hash.CheckPassword(req.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	tokenPair, err := jwt.GenerateTokenPair(user.ID, user.Username, string(user.Role), u.jwtSecret, u.accessTTL, u.refreshTTL)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		User:      user,
		TokenPair: tokenPair,
	}, nil
}

func (u *authUsecase) RefreshToken(ctx context.Context, refreshToken string) (*jwt.TokenPair, error) {
	claims, err := jwt.ValidateToken(refreshToken, u.jwtSecret)
	if err != nil {
		return nil, err
	}

	user, err := u.userRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	if !user.IsActive {
		return nil, ErrUserInactive
	}

	return jwt.GenerateTokenPair(user.ID, user.Username, string(user.Role), u.jwtSecret, u.accessTTL, u.refreshTTL)
}

func (u *authUsecase) GetMe(ctx context.Context, userID string) (*domain.User, error) {
	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}
