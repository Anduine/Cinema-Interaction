package service

import (
	"context"
	"errors"
	"interaction-service/internal/domain"

	"github.com/google/uuid"
)

func (s *InteractionService) GetHistory(ctx context.Context, userID uuid.UUID, page, limit int) ([]*domain.MediaItem, int, error) {
	offset := (page - 1) * limit

	return s.repo.GetHistoryByUserID(ctx, userID, limit, offset)
}

func (s *InteractionService) GetWatchProgress(ctx context.Context, userID uuid.UUID, mediaID, episodeID string, translationID int) (int, bool, error) {
	progress, isCompleted, err := s.repo.GetWatchProgress(ctx, userID.String(), mediaID, episodeID, translationID)
	if err != nil {
		return 0, false, nil
	}

	return progress, isCompleted, nil
}

func (s *InteractionService) SaveWatchProgress(ctx context.Context, userID uuid.UUID, input *domain.UpdateProgressInput) error {
	if input.MediaID == "" {
		return errors.New("відсутні обов'язкові параметри")
	}

	progress := &domain.WatchProgress{
		UserID:          userID.String(),
		MediaID:         input.MediaID,
		SeasonID:        input.SeasonID,
		EpisodeID:       input.EpisodeID,
		TranslationID:   input.TranslationID,
		ProgressSeconds: input.ProgressSeconds,
		IsCompleted:     input.IsCompleted,
	}

	return s.repo.UpsertWatchProgress(ctx, progress)
}
