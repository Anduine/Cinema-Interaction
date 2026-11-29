package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"interaction-service/internal/domain"

	"github.com/google/uuid"
)

func (r *postgresInteractionRepo) GetUsersList(ctx context.Context, limit, offset int) ([]*domain.UserProfile, int, error) {
	var total int

	err := r.db.QueryRowContext(ctx, "SELECT COUNT(id) FROM auth.users").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []*domain.UserProfile{}, 0, nil
	}

	query := `
		SELECT 
			u.id, u.username, u.email, u.role, u.updated_at, u.created_at,
			COALESCE(p.first_name, ''), 
			COALESCE(p.last_name, ''), 
			COALESCE(p.avatar_url, '')
		FROM auth.users u
		LEFT JOIN interaction.user_profiles p ON u.id = p.user_id
		ORDER BY u.created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*domain.UserProfile
	for rows.Next() {
		var u domain.UserProfile

		err := rows.Scan(
			&u.ID, &u.Username, &u.Email, &u.Role, &u.UpdatedAt, &u.CreatedAt,
			&u.FirstName, &u.LastName, &u.AvatarURL,
		)
		if err != nil {
			return nil, 0, err
		}

		users = append(users, &u)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *postgresInteractionRepo) CreateUserProfile(ctx context.Context, input *domain.CreateUserProfileInput) error {
	query := `
		INSERT INTO interaction.user_profiles (user_id, first_name, last_name, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO NOTHING
	`

	_, err := r.db.ExecContext(ctx, query,
		input.UserID,
		input.FirstName,
		input.LastName,
		time.Now().UTC(),
	)
	if err != nil {
		return fmt.Errorf("помилка створення профілю користувача: %w", err)
	}

	return nil
}

func (r *postgresInteractionRepo) UpdateUser(ctx context.Context, input *domain.UpdateUserInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	updateUserQuery := `
		UPDATE auth.users 
		SET username = $1, email = $2, role = $3, updated_at = $4
		WHERE id = $5
	`
	_, err = tx.ExecContext(ctx, updateUserQuery, input.Username, input.Email, input.Role, time.Now().UTC(), input.UserID)
	if err != nil {
		return fmt.Errorf("помилка оновлення users: %w", err)
	}

	upsertProfileQuery := `
		INSERT INTO interaction.user_profiles (user_id, first_name, last_name, bio, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) 
		DO UPDATE SET 
			first_name = EXCLUDED.first_name,
			last_name = EXCLUDED.last_name,
			bio = EXCLUDED.bio,
			updated_at = EXCLUDED.updated_at
	`

	_, err = tx.ExecContext(ctx, upsertProfileQuery,
		input.UserID, input.FirstName, input.LastName, input.Bio, time.Now().UTC(),
	)
	if err != nil {
		return fmt.Errorf("помилка оновлення user_profiles: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("помилка коміту транзакції: %w", err)
	}

	return nil
}

func (r *postgresInteractionRepo) DeleteUser(ctx context.Context, id uuid.UUID) (string, error) {
	var avatarURL string

	getAvatarQuery := `
		SELECT COALESCE(p.avatar_url, '') 
		FROM auth.users u
		LEFT JOIN interaction.user_profiles p ON u.id = p.user_id
		WHERE u.id = $1
	`
	err := r.db.QueryRowContext(ctx, getAvatarQuery, id).Scan(&avatarURL)
	if err != nil && err != sql.ErrNoRows {
		return "", fmt.Errorf("помилка отримання аватара: %w", err)
	}

	// Видаляємо користувача (Каскадне видалення знищить і профіль)
	deleteQuery := `DELETE FROM auth.users WHERE id = $1`
	res, err := r.db.ExecContext(ctx, deleteQuery, id)
	if err != nil {
		return "", fmt.Errorf("помилка видалення користувача: %w", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return "", errors.New("користувача не знайдено")
	}

	return avatarURL, nil
}
