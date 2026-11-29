package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"interaction-service/internal/domain"

	"github.com/google/uuid"
)

func (r *postgresInteractionRepo) GetAverageByMedia(ctx context.Context, mediaID uuid.UUID) (*domain.MediaRatingAverage, error) {
	query := `
		SELECT 
			COALESCE(AVG(score), 0) as average_score,
			COUNT(score) as total_votes
		FROM media.media_ratings
		WHERE media_id = $1
	`

	result := &domain.MediaRatingAverage{MediaID: mediaID}

	err := r.db.QueryRowContext(ctx, query, mediaID).Scan(&result.Average, &result.TotalVotes)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *postgresInteractionRepo) GetRatingByUserID(ctx context.Context, userID, mediaID uuid.UUID) (int16, error) {
	query := `
		SELECT score
		FROM interaction.media_ratings
		WHERE user_id = $1 AND media_id = $2
	`

	var score int16
	err := r.db.QueryRowContext(ctx, query, userID, mediaID).Scan(&score)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, domain.ErrRatingNotFound
		}
		return 0, err
	}

	return score, nil
}

func (r *postgresInteractionRepo) UpsertRating(ctx context.Context, userID, mediaID uuid.UUID, score int16) error {
	query := `
		INSERT INTO interaction.media_ratings (user_id, media_id, score, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, media_id) DO UPDATE
		SET score = EXCLUDED.score,
		  updated_at = EXCLUDED.updated_at
	`

	_, err := r.db.ExecContext(ctx, query, userID, mediaID, score, time.Now().UTC(), time.Now().UTC())
	return err
}

func (r *postgresInteractionRepo) DeleteRating(ctx context.Context, userID, mediaID uuid.UUID) error {
	query := `
		DELETE FROM interaction.media_ratings
		WHERE user_id = $1 AND media_id = $2
	`

	res, err := r.db.ExecContext(ctx, query, userID, mediaID)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domain.ErrRatingNotFound
	}

	return nil
}
