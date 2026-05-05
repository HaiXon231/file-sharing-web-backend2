package service

import (
	"context"
	"time"

	"github.com/dath-251-thuanle/file-sharing-web-backend2/config"
	"github.com/dath-251-thuanle/file-sharing-web-backend2/internal/infrastructure/storage"
	"github.com/dath-251-thuanle/file-sharing-web-backend2/internal/repository"

	"github.com/dath-251-thuanle/file-sharing-web-backend2/pkg/utils"
)

type adminService struct {
	cfg      *config.Config
	fileRepo repository.FileRepository
	authRepo repository.AuthRepository
	storage  storage.Storage
}

func NewAdminService(cfg *config.Config, fr repository.FileRepository, ar repository.AuthRepository, s storage.Storage) AdminService {
	return &adminService{
		cfg:      cfg,
		fileRepo: fr,
		authRepo: ar,
		storage:  s,
	}
}

func (s *adminService) GetSystemPolicy(ctx context.Context) (*config.SystemPolicy, *utils.ReturnStatus) {
	return s.cfg.Policy, nil
}

func toInt(value any) (int, bool) {
	if value == nil {
		return 0, false
	}
	switch v := value.(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	case int64:
		return int(v), true
	default:
		return 0, false
	}
}

func (s *adminService) UpdateSystemPolicy(ctx context.Context, updates map[string]any) (*config.SystemPolicy, *utils.ReturnStatus) {

	currentPolicy := *s.cfg.Policy

	// 1. MaxFileSizeMB
	if val, exists := updates[utils.CamelToSnake("MaxFileSizeMB")]; exists {
		if v, ok := toInt(val); ok {
			if v <= 0 {
				return nil, utils.ResponseMsg(utils.ErrCodeBadRequest, "Max file size must be > 0")
			}
			if v > 10240 {
				return nil, utils.ResponseMsg(utils.ErrCodeBadRequest, "Max file size cannot exceed 10GB (10240 MB)")
			}
			currentPolicy.MaxFileSizeMB = v
		}
	}

	// 2. MinValidityHours
	if val, exists := updates[utils.CamelToSnake("MinValidityHours")]; exists {
		if v, ok := toInt(val); ok {
			if v < 0 {
				return nil, utils.ResponseMsg(utils.ErrCodeBadRequest, "Min validity hours cannot be negative")
			}
			if v > 8760 {
				return nil, utils.ResponseMsg(utils.ErrCodeBadRequest, "Min validity hours cannot exceed 1 year")
			}
			currentPolicy.MinValidityHours = v
		}
	}

	// 3. MaxValidityDays
	if val, exists := updates[utils.CamelToSnake("MaxValidityDays")]; exists {
		if v, ok := toInt(val); ok {
			if v <= 0 {
				return nil, utils.ResponseMsg(utils.ErrCodeBadRequest, "Max validity days must be > 0")
			}
			if v > 3650 {
				return nil, utils.ResponseMsg(utils.ErrCodeBadRequest, "Max validity days cannot exceed 10 years")
			}
			currentPolicy.MaxValidityDays = v
		}
	}

	// 4. DefaultValidityDays
	if val, exists := updates[utils.CamelToSnake("DefaultValidityDays")]; exists {
		if v, ok := toInt(val); ok {
			if v <= 0 {
				return nil, utils.ResponseMsg(utils.ErrCodeBadRequest, "Default validity days must be > 0")
			}
			currentPolicy.DefaultValidityDays = v
		}
	}

	// 5. RequirePasswordMinLength
	if val, exists := updates[utils.CamelToSnake("RequirePasswordMinLength")]; exists {
		if v, ok := toInt(val); ok {
			if v < 0 {
				return nil, utils.ResponseMsg(utils.ErrCodeBadRequest, "Password length cannot be negative")
			}
			if v > 128 { // Ví dụ: Mật khẩu quá dài không cần thiết
				return nil, utils.ResponseMsg(utils.ErrCodeBadRequest, "Password min length cannot exceed 128 characters")
			}
			currentPolicy.RequirePasswordMinLength = v
		}
	}

	if currentPolicy.DefaultValidityDays > currentPolicy.MaxValidityDays {
		return nil, utils.ResponseMsg(utils.ErrCodeBadRequest, "Default validity days cannot be greater than max validity days")
	}

	*s.cfg.Policy = currentPolicy

	return s.cfg.Policy, nil
}

func (s *adminService) CleanupExpiredFiles(ctx context.Context) (int, *utils.ReturnStatus) {
	files, err := s.fileRepo.FindAll(ctx)
	if err.IsErr() {
		return 0, err
	}

	now := time.Now().UTC()
	deletedCount := 0

	for _, file := range files {
		if file.AvailableTo.Before(now) {
			// Use StorageName to locate physical file
			storageName := file.StorageName
			if storageName == "" {
				storageName = file.Id // fallback for legacy records
			}
			if err := s.storage.DeleteFile(storageName); err.IsErr() {
				continue
			}

			if err := s.fileRepo.DeleteFile(ctx, file.Id); err.IsErr() {
				continue
			}

			deletedCount++
		}
	}

	return deletedCount, nil
}

func (s *adminService) PurgeExpiredBlacklist(ctx context.Context) (int, *utils.ReturnStatus) {
	return s.authRepo.PurgeExpiredBlacklist(ctx)
}
