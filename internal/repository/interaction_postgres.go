package repository

import (
	"context"
	"database/sql"

	"interaction-service/internal/domain"

	"github.com/google/uuid"
)

type postgresInteractionRepo struct {
	db *sql.DB
}

func NewPostgresInteractionRepo(db *sql.DB) domain.IInteractionRepository {
	return &postgresInteractionRepo{db: db}
}

func (r *postgresInteractionRepo) GetListsStatus(ctx context.Context, userID, mediaID uuid.UUID) (*domain.MediaInLists, error) {
	query := `SELECT 
		EXISTS(SELECT 1 FROM interaction.favorites WHERE user_id = $1 AND media_id = $2) as is_fav,
		EXISTS(SELECT 1 FROM interaction.watch_later WHERE user_id = $1 AND media_id = $2) as is_wl,
		EXISTS(SELECT 1 FROM interaction.watch_progress WHERE user_id = $1 AND media_id = $2) as is_hist;
	`

	statuses := &domain.MediaInLists{
		MediaID: mediaID,
	}

	err := r.db.QueryRowContext(ctx, query, userID, mediaID).Scan(
		&statuses.IsFavorite,
		&statuses.IsWatchLater,
		&statuses.IsHistory,
	)

	if err != nil {
		return nil, err
	}

	return statuses, nil
}
