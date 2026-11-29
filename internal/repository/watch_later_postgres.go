package repository

import (
	"context"
	"interaction-service/internal/domain"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

func (r *postgresInteractionRepo) GetWatchLaterByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.MediaItem, int, error) {
	query := `
		SELECT
			m.id, m.title, m.slug, m.release_year, m.rating, m.status, m.poster_url, 
			array_agg(DISTINCT g.name) AS genres_names,
			COUNT(m.id)
		FROM media.media m
		JOIN media.media_genres mg ON m.id = mg.media_id
		JOIN media.genres g ON mg.genre_id = g.id
		JOIN interaction.watch_later wl ON m.id = wl.media_id
		WHERE wl.user_id = $1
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
			&TotalItems)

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

func (r *postgresInteractionRepo) AddToWatchLater(ctx context.Context, userID uuid.UUID, mediaID uuid.UUID) error {
	query := `INSERT INTO interaction.watch_later (user_id, media_id) VALUES ($1, $2);`
	_, err := r.db.ExecContext(ctx, query, userID, mediaID)
	return err
}

func (r *postgresInteractionRepo) RemoveFromWatchLater(ctx context.Context, userID uuid.UUID, mediaID uuid.UUID) error {
	query := `DELETE FROM interaction.watch_later WHERE user_id = $1 AND media_id = $2;`
	_, err := r.db.ExecContext(ctx, query, userID, mediaID)
	return err
}
