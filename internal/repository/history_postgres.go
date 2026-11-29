package repository

import (
	"context"
	"interaction-service/internal/domain"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

func (r *postgresInteractionRepo) GetHistoryByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.MediaItem, int, error) {
	query := `
	SELECT m.id, m.title, m.slug, m.release_year, m.rating, m.status, m.poster_url, 
		array_agg(DISTINCT g.name) AS genres_names,
		COUNT(m.id)
	FROM media.media m
	JOIN media.media_genres mg ON m.id = mg.media_id
	JOIN media.genres g ON mg.genre_id = g.id
	JOIN interaction.watch_progress wp ON m.id = wp.media_id
	WHERE wp.user_id = $1
	GROUP BY m.id, m.title, m.slug, m.release_year, m.rating, m.status, m.poster_url
	ORDER BY m.created_at DESC
	LIMIT $2 OFFSET $3; 
	`

	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var TotalItems int

	var media []*domain.MediaItem
	for rows.Next() {
		var mediaItem domain.MediaItem
		err := rows.Scan(&mediaItem.ID, &mediaItem.Title, &mediaItem.Slug,
			&mediaItem.ReleaseYear, &mediaItem.Rating, &mediaItem.Status,
			&mediaItem.PosterURL, pq.Array(&mediaItem.GenresNames),
			&TotalItems,
		)
		if err != nil {
			return nil, 0, err
		}
		media = append(media, &mediaItem)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return media, TotalItems, nil
}

func (r *postgresInteractionRepo) GetWatchProgress(ctx context.Context, userID, mediaID, episodeID string, translationID int) (int, bool, error) {
	query := `
	  SELECT progress_seconds, is_completed
	  FROM interaction.watch_progress 
	  WHERE user_id = $1 AND media_id = $2 AND episode_id = $3 AND translation_id = $4
	`

	var progress int
	var isCompleted bool
	err := r.db.QueryRowContext(ctx, query, userID, mediaID, episodeID, translationID).Scan(&progress, &isCompleted)

	if err != nil {
		return 0, false, err
	}
	return progress, isCompleted, nil
}

func (r *postgresInteractionRepo) UpsertWatchProgress(ctx context.Context, p *domain.WatchProgress) error {
	query := `
		INSERT INTO interaction.watch_progress (user_id, media_id, season_id, episode_id, translation_id, progress_seconds, is_completed, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (user_id, media_id, episode_id, translation_id) 
		DO UPDATE SET 
			progress_seconds = EXCLUDED.progress_seconds,
			is_completed = EXCLUDED.is_completed,
			updated_at = EXCLUDED.updated_at
	`

	_, err := r.db.ExecContext(ctx, query,
		p.UserID,
		p.MediaID,
		p.SeasonID,
		p.EpisodeID,
		p.TranslationID,
		p.ProgressSeconds,
		p.IsCompleted,
		time.Now().UTC(),
	)

	return err
}

func (r *postgresInteractionRepo) RemoveFromHistory(ctx context.Context, userID uuid.UUID, mediaID uuid.UUID) error {
	query := `DELETE FROM interaction.watch_progress WHERE user_id = $1 AND media_id = $2;`
	_, err := r.db.ExecContext(ctx, query, userID, mediaID)
	return err
}
