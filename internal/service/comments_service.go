package service

import (
	"context"
	"errors"
	"interaction-service/internal/domain"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
)

func (s *InteractionService) GetCommentsByMediaID(ctx context.Context, mediaID uuid.UUID, page, limit int) (*domain.PaginatedCommentsResponse, error) {
	offset := (page - 1) * limit

	flatComments, totalItems, err := s.repo.GetThreadedCommentsByMediaID(ctx, mediaID, limit, offset)
	if err != nil {
		return nil, err
	}

	if totalItems == 0 {
		return &domain.PaginatedCommentsResponse{
			Data:       []*domain.Comment{},
			TotalItems: 0,
			TotalPages: 0,
			Page:       page,
		}, nil
	}

	commentMap := make(map[uuid.UUID]*domain.Comment, len(flatComments))
	var roots []*domain.Comment

	for _, c := range flatComments {
		c.Replies = make([]*domain.Comment, 0)
		commentMap[c.ID] = c
	}

	for _, c := range flatComments {
		if c.ParentID == nil {
			roots = append(roots, c)
		} else {
			// Это ответ. Находим его родителя по O(1) и цепляем к нему
			if parent, exists := commentMap[*c.ParentID]; exists {
				parent.Replies = append(parent.Replies, c)
			}
		}
	}

	sort.Slice(roots, func(i, j int) bool {
		return roots[i].CreatedAt.After(roots[j].CreatedAt)
	})

	totalPages := int(math.Ceil(float64(totalItems) / float64(limit)))

	return &domain.PaginatedCommentsResponse{
		Data:       roots,
		TotalItems: totalItems,
		TotalPages: totalPages,
		Page:       page,
	}, nil
}

func (s *InteractionService) CreateComment(ctx context.Context, userID, mediaID uuid.UUID, parentID *uuid.UUID, content string) (*domain.Comment, error) {
	if content == "" {
		return nil, errors.New("коментар не може бути порожнім")
	}

	comID, _ := uuid.NewV7()

	comment := &domain.Comment{
		ID:        comID,
		UserID:    userID,
		MediaID:   mediaID,
		ParentID:  parentID,
		RootID:    comID,
		Content:   content,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	newComment, err := s.repo.CreateComment(ctx, comment)
	if err != nil {
		return nil, err
	}

	return newComment, nil
}

func (s *InteractionService) ReplyToComment(ctx context.Context, userID, parentID uuid.UUID, content string) (*domain.Comment, error) {
	if content == "" {
		return nil, errors.New("коментар не може бути порожнім")
	}

	parentComment, err := s.repo.GetCommentByID(ctx, parentID)
	if err != nil {
		return nil, domain.ErrParrentCommentNotFound
	}

	comID, _ := uuid.NewV7()

	comment := &domain.Comment{
		ID:        comID,
		UserID:    userID,
		MediaID:   parentComment.MediaID,
		ParentID:  &parentComment.ID,
		RootID:    parentComment.RootID,
		Content:   content,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	newComment, err := s.repo.CreateComment(ctx, comment)
	if err != nil {
		return nil, err
	}

	return newComment, nil
}

func (s *InteractionService) UpdateComment(ctx context.Context, userID, commentID uuid.UUID, content string) error {
	if content == "" {
		return errors.New("коментар не може бути порожнім")
	}

	comment, err := s.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		return errors.New("коментар не знайдено")
	}

	if comment.UserID != userID {
		return domain.ErrInsufficientPermisions
	}

	return s.repo.UpdateComment(ctx, commentID, content)
}

func (s *InteractionService) DeleteComment(ctx context.Context, userID, commentID uuid.UUID) error {
	comment, err := s.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		return err
	}

	if comment.UserID != userID {
		return domain.ErrInsufficientPermisions
	}

	return s.repo.SoftDeleteComment(ctx, commentID)
}
