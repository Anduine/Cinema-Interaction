package service

import (
	"interaction-service/internal/domain"
)

type InteractionService struct {
	repo         domain.IInteractionRepository
	storage      domain.IFileStorage
	avatarBucket string
}

func NewInteractionService(repo domain.IInteractionRepository, FileStorage domain.IFileStorage, bucket string) *InteractionService {
	return &InteractionService{
		repo:         repo,
		storage:      FileStorage,
		avatarBucket: bucket,
	}
}
