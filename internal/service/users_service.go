package service

import (
	"context"
	"log/slog"

	"interaction-service/internal/domain"

	"github.com/google/uuid"
)

func (s *InteractionService) GetUsersList(ctx context.Context, page, limit int) ([]*domain.UserProfile, int, error) {
	offset := (page - 1) * limit
	return s.repo.GetUsersList(ctx, limit, offset)
}

func (s *InteractionService) CreateUserProfile(ctx context.Context, input *domain.CreateUserProfileInput) error {
	return s.repo.CreateUserProfile(ctx, input)
}

func (s *InteractionService) UpdateUser(ctx context.Context, input *domain.UpdateUserInput) error {
	return s.repo.UpdateUser(ctx, input)
}

func (s *InteractionService) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	avatarURL, err := s.repo.DeleteUser(ctx, userID)
	if err != nil {
		return err
	}

	if avatarURL != "" {
		go func(url string) {
			bgCtx := context.Background()

			// наприклад "avatars/uuid.jpg"
			objectName := s.storage.ExtractObjectNameFromURL(url)
			if objectName == "" {
				slog.Debug("Не вдалося розпарсити URL аватара", "url", url)
				return
			}

			err := s.storage.Delete(bgCtx, s.avatarBucket, objectName)
			if err != nil {
				slog.Debug("Помилка видалення аватара з MinIO", "object", objectName, "err", err)
			} else {
				slog.Debug("Аватар успішно видалено", "object", objectName)
			}
		}(avatarURL)
	}

	return nil
}
