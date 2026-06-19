package service

import (
	"context"
	"errors"
	"interaction-service/internal/domain"

	"github.com/google/uuid"
)

func (s *InteractionService) GetMediaAverageRating(ctx context.Context, mediaID uuid.UUID) (*domain.MediaRatingAverage, error) {
	return s.repo.GetAverageByMedia(ctx, mediaID)
}

func (s *InteractionService) GetMyRating(ctx context.Context, userID, mediaID uuid.UUID) (int16, error) {
	score, err := s.repo.GetRatingByUserID(ctx, userID, mediaID)
	if err != nil {
		if errors.Is(err, domain.ErrRatingNotFound) {
			// якщо оцінки немає, повертає 0
			return 0, nil
		}
		return 0, err
	}

	return score, nil
}

func (s *InteractionService) SetRating(ctx context.Context, userID, mediaID uuid.UUID, score int16) error {
	if score < 1 || score > 10 {
		return errors.New("оцінка повинна бути від 1 до 10")
	}

	if err := s.repo.UpsertRating(ctx, userID, mediaID, score); err != nil {
		return err
	}

	// Опціонально: тут можна відправити подію в RabbitMQ
	// щоб media-catalog-service перерахував кеш середнього рейтингу фільму.
	// s.rabbitMQ.Publish("rating.updated", map[string]string{"media_id": mediaID.String()})

	return nil
}

func (s *InteractionService) RemoveRating(ctx context.Context, userID, mediaID uuid.UUID) error {
	return s.repo.DeleteRating(ctx, userID, mediaID)
}
