package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"interaction-service/internal/domain"

	"github.com/google/uuid"
)

func (r *postgresInteractionRepo) GetProfileByID(ctx context.Context, userID uuid.UUID) (*domain.UserProfile, error) {
	query := `
		SELECT up.user_id, u.username, u.email,up.first_name, up.last_name, up.avatar_url, up.bio, up.updated_at
		FROM interaction.user_profiles up
		JOIN auth.users u ON up.user_id = u.id
		WHERE user_id = $1
	`

	profile := &domain.UserProfile{}

	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&profile.ID,
		&profile.Username,
		&profile.Email,
		&profile.FirstName,
		&profile.LastName,
		&profile.AvatarURL,
		&profile.Bio,
		&profile.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrProfileNotFound
		}
		return nil, err
	}

	return profile, nil
}

func (r *postgresInteractionRepo) GetProfileByUsername(ctx context.Context, username string) (*domain.UserProfile, error) {
	query := `
		SELECT up.user_id, u.username, u.email, up.first_name, up.last_name, up.avatar_url, up.bio
		FROM user_profiles up
		JOIN auth.users u ON up.user_id = u.id
		WHERE u.username = $1
	`

	profile := &domain.UserProfile{}
	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&profile.ID,
		&profile.Username,
		&profile.Email,
		&profile.FirstName,
		&profile.LastName,
		&profile.AvatarURL,
		&profile.Bio,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrProfileNotFound
		}
		return nil, err
	}

	return profile, nil
}

func (r *postgresInteractionRepo) UpsertProfile(ctx context.Context, profile *domain.UserProfile) error {
	query := `
		INSERT INTO interaction.user_profiles (user_id, first_name, last_name, bio, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE
		SET first_name = EXCLUDED.first_name, last_name = EXCLUDED.last_name, 
			bio = EXCLUDED.bio, updated_at = EXCLUDED.updated_at
	`

	_, err := r.db.ExecContext(ctx, query, profile.ID, profile.FirstName, profile.LastName, profile.Bio, profile.UpdatedAt)

	return err
}

func (r *postgresInteractionRepo) UpdateAvatar(ctx context.Context, userID uuid.UUID, avatarURL string) error {
	query := `
		INSERT INTO interaction.user_profiles (user_id, avatar_url, updated_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE
		SET avatar_url = EXCLUDED.avatar_url,
		  updated_at = EXCLUDED.updated_at
	`

	_, err := r.db.ExecContext(ctx, query, userID, avatarURL, time.Now().UTC())
	return err
}
