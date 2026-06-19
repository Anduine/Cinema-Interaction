package rest

import (
	"interaction-service/internal/domain"
	"interaction-service/internal/lib/responseHTTP"
	"interaction-service/pkg/middleware"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *InteractionHandler) GetListsStatus(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("GetListsStatus: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	mediaIDstr := chi.URLParam(r, "mediaID")
	mediaID, err := uuid.Parse(mediaIDstr)
	if mediaIDstr == "" || err != nil {
		slog.Debug("GetListsStatus: невірний URL параметр:", "mediaID", mediaIDstr)
		responseHTTP.JSONError(w, "Невірний URL параметр", http.StatusBadRequest)
		return
	}

	statuses, err := h.service.GetMediaInListsStatus(r.Context(), userID, mediaID)
	if err != nil {
		slog.Debug("GetListsStatus: помилка при отриманіні статусів списків:", "userID", userID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при отриманні списку статусів списків", http.StatusInternalServerError)
		return
	}

	resp := &domain.MediaListsStatusResponse{
		Data: statuses,
	}

	responseHTTP.JSONResp(w, resp, http.StatusOK)
}

func (h *InteractionHandler) GetWatchLater(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("GetWatchLater: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 50 {
		limit = 20
	}

	mediaList, totalItems, err := h.service.GetListMedia(r.Context(), userID, "WatchLater", page, limit)
	if err != nil {
		slog.Debug("GetWatchLater: помилка при отриманіні списку WatchLater:", "userID", userID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при отриманні списку Дивитися потім", http.StatusInternalServerError)
	}

	resp := &domain.MediaListResponse{
		Data:       mediaList,
		TotalItems: totalItems,
		TotalPages: totalItems / limit,
		Page:       page,
		Limit:      limit,
	}

	responseHTTP.JSONResp(w, resp, http.StatusOK)
}

func (h *InteractionHandler) GetFavorites(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("GetFavorites: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 50 {
		limit = 20
	}

	mediaList, totalItems, err := h.service.GetListMedia(r.Context(), userID, "Favorites", page, limit)
	if err != nil {
		slog.Debug("GetFavorites: помилка при отриманіні списку Favorites:", "userID", userID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при отриманні списку Обране", http.StatusInternalServerError)
	}

	resp := &domain.MediaListResponse{
		Data:       mediaList,
		TotalItems: totalItems,
		TotalPages: totalItems / limit,
		Page:       page,
		Limit:      limit,
	}

	responseHTTP.JSONResp(w, resp, http.StatusOK)
}

func (h *InteractionHandler) AddToWatchLater(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("AddToWatchLater: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	input := domain.AddToListInput{}
	err := responseHTTP.DecodeJSONBody(r, &input)
	if err != nil {
		slog.Debug("AddToWatchLater: Некоректний формат JSON запиту:", "error", err.Error())
		responseHTTP.JSONError(w, "Некоректний формат запиту", http.StatusBadRequest)
		return
	}

	err = h.service.AddToList(r.Context(), userID, "WatchLater", input.MediaID)
	if err != nil {
		slog.Debug("AddToWatchLater: помилка при додаванні в WatchLater:", "userID", userID, "mediaID", input.MediaID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при додаванні в Дивитися потім", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Медіа успішно додано до Дивитися потім", http.StatusOK)
}

func (h *InteractionHandler) AddToFavorites(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("AddToFavorites: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	input := domain.AddToListInput{}
	err := responseHTTP.DecodeJSONBody(r, &input)
	if err != nil {
		slog.Debug("AddToFavorites: Некоректний формат JSON запиту:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	err = h.service.AddToList(r.Context(), userID, "Favorites", input.MediaID)
	if err != nil {
		slog.Debug("AddToFavorites: помилка при додаванні в Favorites:", "userID", userID, "mediaID", input.MediaID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при додаванні в Обране", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Медіа успішно додано до Обране", http.StatusOK)
}

func (h *InteractionHandler) RemoveFromWatchLater(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("RemoveFromWatchLater: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	mediaIDstr := chi.URLParam(r, "mediaID")
	mediaID, err := uuid.Parse(mediaIDstr)
	if mediaIDstr == "" || err != nil {
		slog.Debug("RemoveFromWatchLater: невірний URL параметр:", "mediaID", mediaIDstr)
		responseHTTP.JSONError(w, "Невірний URL параметр", http.StatusBadRequest)
		return
	}

	err = h.service.RemoveFromList(r.Context(), userID, "WatchLater", mediaID)
	if err != nil {
		slog.Debug("RemoveFromWatchLater: помилка при видаленні з WatchLater:", "userID", userID, "mediaID", mediaID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при видаленні з Дивитися потім", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Медіа успішно видалено з Дивитися потім", http.StatusOK)
}

func (h *InteractionHandler) RemoveFromFavorites(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("RemoveFromFavorites: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	mediaIDstr := chi.URLParam(r, "mediaID")
	mediaID, err := uuid.Parse(mediaIDstr)
	if mediaIDstr == "" || err != nil {
		slog.Debug("RemoveFromFavorites: невірний URL параметр:", "mediaID", mediaIDstr)
		responseHTTP.JSONError(w, "Невірний URL параметр", http.StatusBadRequest)
		return
	}

	err = h.service.RemoveFromList(r.Context(), userID, "Favorites", mediaID)
	if err != nil {
		slog.Debug("RemoveFromFavorites: помилка при видаленні з Favorites:", "userID", userID, "mediaID", mediaID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при видаленні з Обране", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Медіа успішно видалено з Обране", http.StatusOK)
}
