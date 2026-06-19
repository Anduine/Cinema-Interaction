package service

import (
	"context"
	"interaction-service/internal/domain"

	"github.com/google/uuid"
)

func (s *InteractionService) GetMediaInListsStatus(ctx context.Context, userID uuid.UUID, mediaID uuid.UUID) (*domain.MediaInLists, error) {
	return s.repo.GetListsStatus(ctx, userID, mediaID)
}

func (s *InteractionService) GetListMedia(ctx context.Context, userID uuid.UUID, listName string, page, limit int) ([]*domain.MediaItem, int, error) {
	offset := (page - 1) * limit

	switch listName {
	case "WatchLater":
		return s.repo.GetWatchLaterByUserID(ctx, userID, limit, offset)
	case "Favorites":
		return s.repo.GetFavoritesByUserID(ctx, userID, limit, offset)
	default:
		return nil, 0, nil
	}
}

func (s *InteractionService) AddToList(ctx context.Context, userID uuid.UUID, listName string, mediaID uuid.UUID) error {
	switch listName {
	case "WatchLater":
		return s.repo.AddToWatchLater(ctx, userID, mediaID)
	case "Favorites":
		return s.repo.AddToFavorites(ctx, userID, mediaID)
	default:
		return nil
	}
}

func (s *InteractionService) RemoveFromList(ctx context.Context, userID uuid.UUID, listName string, mediaID uuid.UUID) error {
	switch listName {
	case "WatchLater":
		return s.repo.RemoveFromWatchLater(ctx, userID, mediaID)
	case "Favorites":
		return s.repo.RemoveFromFavorites(ctx, userID, mediaID)
	default:
		return nil
	}
}
