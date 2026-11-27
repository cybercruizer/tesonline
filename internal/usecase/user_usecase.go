package usecase

import (
	"context"
	"errors"

	"tesonline/internal/domain"
	"tesonline/internal/pkg/hash"
	repo "tesonline/internal/repository/gorm"
)

var (
	ErrUsernameTaken = errors.New("username sudah digunakan")
	ErrInvalidRole   = errors.New("role tidak valid (harus admin, guru, atau siswa)")
)

type CreateUserRequest struct {
	Username    string      `json:"username" validate:"required,min=3,max=100"`
	Password    string      `json:"password" validate:"required,min=6"`
	NamaLengkap string      `json:"nama_lengkap" validate:"required"`
	Role        domain.Role `json:"role" validate:"required"`
	FotoURL     string      `json:"foto_url,omitempty"`
	IsActive    *bool       `json:"is_active,omitempty"`

	// Profile Guru
	NIP string `json:"nip,omitempty"`

	// Profile Siswa
	NIS       string `json:"nis,omitempty"`
	KelasID   string `json:"kelas_id,omitempty"`
	JurusanID string `json:"jurusan_id,omitempty"`
}

type UpdateUserRequest struct {
	NamaLengkap string `json:"nama_lengkap,omitempty"`
	Password    string `json:"password,omitempty" validate:"omitempty,min=6"`
	FotoURL     string `json:"foto_url,omitempty"`
	IsActive    *bool  `json:"is_active,omitempty"`

	// Profile Guru
	NIP string `json:"nip,omitempty"`

	// Profile Siswa
	NIS       string `json:"nis,omitempty"`
	KelasID   string `json:"kelas_id,omitempty"`
	JurusanID string `json:"jurusan_id,omitempty"`
}

type UserUsecase interface {
	CreateUser(ctx context.Context, req CreateUserRequest) (*domain.User, error)
	GetUsers(ctx context.Context, filter repo.UserFilter) ([]domain.User, int64, error)
	GetUserByID(ctx context.Context, id string) (*domain.User, error)
	UpdateUser(ctx context.Context, id string, req UpdateUserRequest) (*domain.User, error)
	DeleteUser(ctx context.Context, id string) error
}

type userUsecase struct {
	userRepo repo.UserRepository
}

func NewUserUsecase(userRepo repo.UserRepository) UserUsecase {
	return &userUsecase{userRepo: userRepo}
}

func (u *userUsecase) CreateUser(ctx context.Context, req CreateUserRequest) (*domain.User, error) {
	if req.Role != domain.RoleAdmin && req.Role != domain.RoleGuru && req.Role != domain.RoleSiswa {
		return nil, ErrInvalidRole
	}

	existing, err := u.userRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrUsernameTaken
	}

	hashedPassword, err := hash.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	user := &domain.User{
		Username:     req.Username,
		PasswordHash: hashedPassword,
		NamaLengkap:  req.NamaLengkap,
		Role:         req.Role,
		FotoURL:      req.FotoURL,
		IsActive:     isActive,
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	if req.Role == domain.RoleGuru {
		guruProfile := &domain.GuruProfile{
			UserID: user.ID,
			NIP:    req.NIP,
		}
		if err := u.userRepo.CreateGuruProfile(ctx, guruProfile); err != nil {
			return nil, err
		}
		user.GuruProfile = guruProfile
	} else if req.Role == domain.RoleSiswa {
		var kID *string
		if req.KelasID != "" {
			kID = &req.KelasID
		}
		var jID *string
		if req.JurusanID != "" {
			jID = &req.JurusanID
		}
		siswaProfile := &domain.SiswaProfile{
			UserID:    user.ID,
			NIS:       req.NIS,
			KelasID:   kID,
			JurusanID: jID,
		}
		if err := u.userRepo.CreateSiswaProfile(ctx, siswaProfile); err != nil {
			return nil, err
		}
		user.SiswaProfile = siswaProfile
	}

	return user, nil
}

func (u *userUsecase) GetUsers(ctx context.Context, filter repo.UserFilter) ([]domain.User, int64, error) {
	return u.userRepo.FindAll(ctx, filter)
}

func (u *userUsecase) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	user, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (u *userUsecase) UpdateUser(ctx context.Context, id string, req UpdateUserRequest) (*domain.User, error) {
	user, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	if req.NamaLengkap != "" {
		user.NamaLengkap = req.NamaLengkap
	}
	if req.FotoURL != "" {
		user.FotoURL = req.FotoURL
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}
	if req.Password != "" {
		hashedPass, err := hash.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = hashedPass
	}

	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	if user.Role == domain.RoleGuru && req.NIP != "" {
		if user.GuruProfile != nil {
			user.GuruProfile.NIP = req.NIP
			if err := u.userRepo.UpdateGuruProfile(ctx, user.GuruProfile); err != nil {
				return nil, err
			}
		} else {
			profile := &domain.GuruProfile{UserID: user.ID, NIP: req.NIP}
			if err := u.userRepo.CreateGuruProfile(ctx, profile); err != nil {
				return nil, err
			}
			user.GuruProfile = profile
		}
	} else if user.Role == domain.RoleSiswa {
		if user.SiswaProfile != nil {
			if req.NIS != "" {
				user.SiswaProfile.NIS = req.NIS
			}
			if req.KelasID != "" {
				user.SiswaProfile.KelasID = &req.KelasID
			}
			if req.JurusanID != "" {
				user.SiswaProfile.JurusanID = &req.JurusanID
			}
			if err := u.userRepo.UpdateSiswaProfile(ctx, user.SiswaProfile); err != nil {
				return nil, err
			}
		} else {
			var kID *string
			if req.KelasID != "" {
				kID = &req.KelasID
			}
			var jID *string
			if req.JurusanID != "" {
				jID = &req.JurusanID
			}
			profile := &domain.SiswaProfile{
				UserID:    user.ID,
				NIS:       req.NIS,
				KelasID:   kID,
				JurusanID: jID,
			}
			if err := u.userRepo.CreateSiswaProfile(ctx, profile); err != nil {
				return nil, err
			}
			user.SiswaProfile = profile
		}
	}

	return user, nil
}

func (u *userUsecase) DeleteUser(ctx context.Context, id string) error {
	user, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}
	return u.userRepo.Delete(ctx, id)
}
