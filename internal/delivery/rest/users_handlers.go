package rest

import (
	"interaction-service/internal/domain"
	"interaction-service/internal/lib/responseHTTP"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *InteractionHandler) GetUsersList(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 50 {
		limit = 20
	}

	users, totalItems, err := h.service.GetUsersList(r.Context(), page, limit)
	if err != nil {
		slog.Debug("GetUserList: помилка при отриманні списку користувачів:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при отриманні списку користувачів", http.StatusInternalServerError)
		return
	}

	totalPages := (totalItems + limit - 1) / limit

	resp := &domain.UserListResponse{
		Data:       users,
		TotalItems: totalItems,
		TotalPages: totalPages,
		Page:       page,
		Limit:      limit,
	}

	responseHTTP.JSONResp(w, resp, http.StatusOK)
}

func (h *InteractionHandler) CreateUserProfile(w http.ResponseWriter, r *http.Request) {
	input := &domain.CreateUserProfileInput{}
	if err := responseHTTP.DecodeJSONBody(r, input); err != nil {
		slog.Debug("CreateUserProfile: Некоректний формат даних", "error", err.Error())
		responseHTTP.JSONError(w, "Некоректний формат даних", http.StatusBadRequest)
		return
	}

	if input.UserID == uuid.Nil {
		slog.Debug("CreateUserProfile: некоректний userId = uuid.Nil")
		responseHTTP.JSONError(w, "Некоректний userId", http.StatusBadRequest)
		return
	}

	if err := h.service.CreateUserProfile(r.Context(), input); err != nil {
		slog.Debug("CreateUserProfile: помилка створення профілю", "userID", input.UserID, "error", err)
		responseHTTP.JSONError(w, "Помилка при створенні профілю", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Профіль успішно створено", http.StatusCreated)
}

func (h *InteractionHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	input := &domain.UpdateUserInput{}
	err := responseHTTP.DecodeJSONBody(r, input)
	if err != nil {
		slog.Debug("UpdateUser: Некоректний формат даних:", "error", err.Error())
		responseHTTP.JSONError(w, "Некоректний формат даних", http.StatusBadRequest)
		return
	}

	err = h.service.UpdateUser(r.Context(), input)
	if err != nil {
		slog.Debug("UpdateUser: помилка при оновленні користувача:", "userID", input.UserID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при оновленні користувача", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Користувача успішно оновлено", http.StatusOK)
}

func (h *InteractionHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "userID")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		slog.Debug("DeleteUser: Некоректний ID юзера:", "userIDStr", userIDStr, "error", err.Error())
		responseHTTP.JSONError(w, "Некоректний ID юзера", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteUser(r.Context(), userID)
	if err != nil {
		slog.Debug("DeleteUser: помилка при видаленні користувача:", "userID", userID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при видаленні користувача", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Користувача успішно видалено", http.StatusOK)
}
