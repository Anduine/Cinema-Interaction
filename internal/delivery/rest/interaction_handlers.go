package rest

import (
	"interaction-service/internal/service"
)

type InteractionHandler struct {
	service *service.InteractionService
}

func NewInteractionHandler(service *service.InteractionService) *InteractionHandler {
	return &InteractionHandler{
		service: service,
	}
}
