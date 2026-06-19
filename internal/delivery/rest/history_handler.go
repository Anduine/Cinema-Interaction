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

func (h *InteractionHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("GetHistory: отказ у доступі:", "userID", userID)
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

	mediaList, totalItems, err := h.service.GetHistory(r.Context(), userID, page, limit)
	if err != nil {
		slog.Debug("GetHistory: помилка при отриманіні списку History:", "userID", userID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при отриманні списку Історії", http.StatusInternalServerError)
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

func (h *InteractionHandler) GetProgress(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("GetHistory: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	mediaID := r.URL.Query().Get("media_id")
	episodeID := r.URL.Query().Get("episode_id")
	translationID, _ := strconv.Atoi(r.URL.Query().Get("translation_id"))

	if mediaID == "" || episodeID == "" || translationID == 0 {
		slog.Debug("GetProgress: відступні параметри:", "mediaID", mediaID, "episodeID", episodeID, "translationID", translationID)
		responseHTTP.JSONError(w, "Відступні обов'язкові параметри", http.StatusBadRequest)
		return
	}

	seconds, isCompleted, err := h.service.GetWatchProgress(r.Context(), userID, mediaID, episodeID, translationID)
	if err != nil {
		slog.Debug("GetProgress: помилка отримання прогресу:", "userID", userID, "mediaID", mediaID, "episodeID", episodeID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка отримання прогресу перегляду", http.StatusInternalServerError)
		return
	}

	resp := &domain.WatchProgressResponse{
		Data: &domain.WatchProgress{
			MediaID:         mediaID,
			EpisodeID:       episodeID,
			TranslationID:   translationID,
			ProgressSeconds: seconds,
			IsCompleted:     isCompleted,
		},
	}

	responseHTTP.JSONResp(w, resp, http.StatusOK)
}

func (h *InteractionHandler) UpdateProgress(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("UpdateProgress: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	var input domain.UpdateProgressInput
	err := responseHTTP.DecodeJSONBody(r, &input)
	if err != nil {
		slog.Debug("UpdateProgress: Некоректний формат JSON запиту:", "error", err.Error(), "input", input)
		responseHTTP.JSONError(w, "Некоректний формат запиту", http.StatusBadRequest)
		return
	}

	slog.Debug("UpdateProgress: параметри:", "mediaID", input.MediaID, "seasonID", input.SeasonID, "episodeID", input.EpisodeID, "translationID", input.TranslationID)

	err = h.service.SaveWatchProgress(r.Context(), userID, &input)
	if err != nil {
		slog.Debug("UpdateProgress: Помилка збереження прогресу", "error", err)
		responseHTTP.JSONError(w, "Помилка сервера", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Прогрес збережено", http.StatusOK)
}

func (h *InteractionHandler) RemoveFromHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("RemoveFromHistory: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	mediaIDstr := chi.URLParam(r, "mediaID")
	mediaID, err := uuid.Parse(mediaIDstr)
	if mediaIDstr == "" || err != nil {
		slog.Debug("RemoveFromHistory: невірний URL параметр:", "mediaID", mediaIDstr)
		responseHTTP.JSONError(w, "Невірний URL параметр", http.StatusBadRequest)
		return
	}

	err = h.service.RemoveFromList(r.Context(), userID, "History", mediaID)
	if err != nil {
		slog.Debug("RemoveFromHistory: помилка при видаленні з History:", "userID", userID, "mediaID", mediaID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при видаленні з Історію", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Медіа успішно видалено з Історії", http.StatusOK)
}
