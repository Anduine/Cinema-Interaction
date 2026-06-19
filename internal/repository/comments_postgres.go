package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"interaction-service/internal/domain"

	"github.com/google/uuid"
)

func (r *postgresInteractionRepo) GetCommentByID(ctx context.Context, commentID uuid.UUID) (*domain.Comment, error) {
	query := `
		SELECT id, user_id, media_id, parent_id, root_id, content, created_at, updated_at
		FROM comments
		WHERE id = $1 AND deleted_at IS NULL
	`

	comment := &domain.Comment{}
	var parentID sql.NullString

	err := r.db.QueryRowContext(ctx, query, commentID).Scan(
		&comment.ID,
		&comment.UserID,
		&comment.MediaID,
		&parentID,
		&comment.RootID,
		&comment.Content,
		&comment.CreatedAt,
		&comment.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrCommentNotFound
		}
		return nil, err
	}

	if parentID.Valid {
		parsedUUID, _ := uuid.Parse(parentID.String)
		comment.ParentID = &parsedUUID
	}

	return comment, nil
}

func (r *postgresInteractionRepo) GetThreadedCommentsByMediaID(ctx context.Context, mediaID uuid.UUID, limit, offset int) ([]*domain.Comment, int, error) {
	query := `
		WITH page_roots AS (
			-- 1. Находим корневые комментарии для текущей страницы
			SELECT id FROM comments
			WHERE media_id = $1 AND parent_id IS NULL AND deleted_at IS NULL
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3
		), total_count AS (
			-- 2. Считаем общее количество корней (для фронтенд-пагинации)
			SELECT COUNT(id) AS total FROM comments
			WHERE media_id = $1 AND parent_id IS NULL AND deleted_at IS NULL
		)
		-- 3. Достаем сами корни И ВСЕ их ответы любой глубины
		SELECT 
			c.id, c.user_id, c.media_id, c.parent_id, c.root_id, c.content, c.created_at, c.updated_at, u.id, u.username, up.avatar_url,
			(SELECT total FROM total_count) as total_roots
		FROM comments c
		JOIN users u ON c.user_id = u.id
		LEFT JOIN user_profiles up ON u.id = up.user_id
		WHERE c.media_id = $1 
		  AND c.root_id IN (SELECT id FROM page_roots) 
		  AND c.deleted_at IS NULL
		ORDER BY c.created_at ASC;
	`

	rows, err := r.db.QueryContext(ctx, query, mediaID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var comments []*domain.Comment
	var totalItems int

	for rows.Next() {
		var c domain.Comment
		var parentID sql.NullString
		var total sql.NullInt32

		var authorID uuid.UUID
		var authorUsername string
		var avatarURL sql.NullString

		err := rows.Scan(
			&c.ID, &c.UserID, &c.MediaID, &parentID, &c.RootID, &c.Content, &c.CreatedAt, &c.UpdatedAt,
			&authorID, &authorUsername, &avatarURL,
			&total,
		)
		if err != nil {
			return nil, 0, err
		}

		if parentID.Valid {
			parsedUUID, _ := uuid.Parse(parentID.String)
			c.ParentID = &parsedUUID
		}

		if total.Valid {
			totalItems = int(total.Int32)
		}

		c.Author = &domain.CommentAuthor{
			ID:       authorID,
			Username: authorUsername,
		}

		if avatarURL.Valid {
			c.Author.AvatarURL = avatarURL.String
		}

		comments = append(comments, &c)
	}

	return comments, totalItems, nil
}

func (r *postgresInteractionRepo) GetTopLevelByMediaID(ctx context.Context, mediaID uuid.UUID, limit, offset int) ([]*domain.Comment, int, error) {
	countQuery := `
		SELECT COUNT(id) 
		FROM comments 
		WHERE media_id = $1 AND parent_id IS NULL AND deleted_at IS NULL
	`

	var totalItems int
	err := r.db.QueryRowContext(ctx, countQuery, mediaID).Scan(&totalItems)
	if err != nil {
		return nil, 0, err
	}

	if totalItems == 0 {
		return []*domain.Comment{}, 0, nil
	}

	query := `
		SELECT id, user_id, media_id, parent_id, root_id, content, created_at, updated_at
		FROM comments
		WHERE media_id = $1 AND parent_id IS NULL AND deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, mediaID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var comments []*domain.Comment
	for rows.Next() {
		var c domain.Comment
		var parentID sql.NullString

		err := rows.Scan(
			&c.ID,
			&c.UserID,
			&c.MediaID,
			&parentID,
			&c.RootID,
			&c.Content,
			&c.CreatedAt,
			&c.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if parentID.Valid {
			parsedUUID, _ := uuid.Parse(parentID.String)
			c.ParentID = &parsedUUID
		}

		comments = append(comments, &c)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return comments, totalItems, nil
}

func (r *postgresInteractionRepo) CreateComment(ctx context.Context, comment *domain.Comment) (*domain.Comment, error) {
	query := `
		INSERT INTO comments (id, user_id, media_id, parent_id, root_id, content, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	var parentID sql.NullString
	if comment.ParentID != nil {
		parentID = sql.NullString{String: comment.ParentID.String(), Valid: true}
	}

	_, err := r.db.ExecContext(ctx, query,
		comment.ID,
		comment.UserID,
		comment.MediaID,
		parentID,
		comment.RootID,
		comment.Content,
		comment.CreatedAt,
		comment.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return comment, nil
}

func (r *postgresInteractionRepo) UpdateComment(ctx context.Context, commentID uuid.UUID, content string) error {
	query := `
		UPDATE comments 
		SET content = $1, updated_at = $2
		WHERE id = $3 AND deleted_at IS NULL
	`

	res, err := r.db.ExecContext(ctx, query, content, time.Now().UTC(), commentID)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domain.ErrCommentNotFound
	}

	return nil
}

func (r *postgresInteractionRepo) SoftDeleteComment(ctx context.Context, commentID uuid.UUID) error {
	query := `
		UPDATE comments 
		SET deleted_at = CURRENT_TIMESTAMP 
		WHERE id = $1 AND deleted_at IS NULL
	`

	res, err := r.db.ExecContext(ctx, query, commentID)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domain.ErrCommentNotFound
	}

	return nil
}
