package service

import (
	"context"
	"errors"
	"fmt"
	"interaction-service/internal/domain"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

func (s *InteractionService) GetPrivateProfile(ctx context.Context, userID uuid.UUID) (*domain.UserProfile, error) {
	profile, err := s.repo.GetProfileByID(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrProfileNotFound) {
			return &domain.UserProfile{
				UserID:    userID,
				UpdatedAt: time.Now().UTC(),
			}, nil
		}
		return nil, err
	}

	return profile, nil
}

func (s *InteractionService) GetPublicProfile(ctx context.Context, username string) (*domain.UserProfile, error) {
	profile, err := s.repo.GetProfileByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, domain.ErrProfileNotFound) {
			return &domain.UserProfile{
				Username:  username,
				UpdatedAt: time.Now().UTC(),
			}, nil
		}
		return nil, err
	}

	return profile, nil
}

func (s *InteractionService) UpdateProfile(ctx context.Context, userID uuid.UUID, input *domain.UserProfile) error {
	input.UserID = userID
	input.UpdatedAt = time.Now().UTC()

	return s.repo.UpsertProfile(ctx, input)
}

func (s *InteractionService) UploadAvatar(ctx context.Context, userID uuid.UUID, fileData []byte, contentType, fileExtension string) (string, error) {
	profile, err := s.repo.GetProfileByID(ctx, userID)
	if err != nil {
		return "", err
	}

	if profile != nil && profile.AvatarURL != "" {
		oldObjectName := s.storage.ExtractObjectNameFromURL(profile.AvatarURL)
		_ = s.storage.Delete(ctx, s.avatarBucket, oldObjectName)
	}

	objectName := fmt.Sprintf("%s-%d%s", userID.String(), time.Now().Unix(), fileExtension)

	avatarURL, err := s.storage.Upload(ctx, s.avatarBucket, objectName, fileData, contentType)
	if err != nil {
		slog.Debug("Помилка завантаження файлу в MinIO:", "bucket", s.avatarBucket, "objectName", objectName, "error", err.Error())
		return "", errors.New("не вдалося зберегти файл")
	}

	if err := s.repo.UpdateAvatar(ctx, userID, avatarURL); err != nil {
		_ = s.storage.Delete(ctx, s.avatarBucket, objectName)
		slog.Debug("Помилка оновлення URL аватарки в БД:", "error", err.Error())
		return "", errors.New("не вдалося оновити профіль")
	}

	return avatarURL, nil
}

func (s *InteractionService) DeleteAvatar(ctx context.Context, userID uuid.UUID) error {
	profile, err := s.repo.GetProfileByID(ctx, userID)
	if err != nil {
		return err
	}

	if profile.AvatarURL == "" {
		return nil
	}

	// 1. Видаляємо з MinIO
	objectName := s.storage.ExtractObjectNameFromURL(profile.AvatarURL)
	if err := s.storage.Delete(ctx, s.avatarBucket, objectName); err != nil {
		slog.Debug("Не вдалося видалити файл з MinIO", "object", objectName, "error", err.Error())
		// Продовжуємо виконання, щоб хоча б з БД видалити посилання
	}

	// 2. Встановлюємо avatar_url
	if err := s.repo.UpdateAvatar(ctx, userID, ""); err != nil {
		return errors.New("не вдалося оновити дані профілю")
	}

	return nil
}
