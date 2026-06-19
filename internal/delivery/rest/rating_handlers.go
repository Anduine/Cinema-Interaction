package rest

import (
	"errors"
	"interaction-service/internal/domain"
	"interaction-service/internal/lib/responseHTTP"
	"interaction-service/pkg/middleware"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *InteractionHandler) GetMediaAverageRating(w http.ResponseWriter, r *http.Request) {
	mediaIDStr := chi.URLParam(r, "mediaID")
	mediaID, err := uuid.Parse(mediaIDStr)
	if err != nil {
		slog.Debug("GetMediaAverageRating: некоректний ID медіа:", "mediaIDStr", mediaIDStr, "error", err.Error())
		responseHTTP.JSONError(w, "Некоректний ID медіа", http.StatusBadRequest)
		return
	}

	avgRating, err := h.service.GetMediaAverageRating(r.Context(), mediaID)
	if err != nil {
		slog.Debug("GetMediaAverageRating: Помилка при отриманні середнього рейтингу", "media_id", mediaID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при отриманні середнього рейтингу", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONResp(w, avgRating, http.StatusOK)
}

func (h *InteractionHandler) GetMyRating(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("GetMyRating: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	mediaIDStr := chi.URLParam(r, "mediaID")
	mediaID, err := uuid.Parse(mediaIDStr)
	if err != nil {
		slog.Debug("GetMyRating: некоректний ID медіа:", "mediaIDStr", mediaIDStr, "error", err.Error())
		responseHTTP.JSONError(w, "Некоректний ID медіа", http.StatusBadRequest)
		return
	}

	score, err := h.service.GetMyRating(r.Context(), userID, mediaID)
	if err != nil {
		slog.Debug("GetMyRating: помилка при отриманні рейтингу:", "user_id", userID, "media_id", mediaID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при отриманні рейтингу", http.StatusInternalServerError)
		return
	}

	resp := &domain.RatingResponse{
		Data: score,
	}

	responseHTTP.JSONResp(w, resp, http.StatusOK)
}

func (h *InteractionHandler) SetRating(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("SetRating: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	mediaIDStr := chi.URLParam(r, "mediaID")
	mediaID, err := uuid.Parse(mediaIDStr)
	if err != nil {
		slog.Debug("SetRating: некоректний ID медіа:", "mediaIDStr", mediaIDStr, "error", err.Error())
		responseHTTP.JSONError(w, "Некоректний ID медіа", http.StatusBadRequest)
		return
	}

	input := &domain.RatingInput{}

	if err := responseHTTP.DecodeJSONBody(r, &input); err != nil {
		slog.Debug("SetRating: невірне тіло запиту:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	err = h.service.SetRating(r.Context(), userID, mediaID, input.Score)
	if err != nil {
		slog.Debug("SetRating: помилка при встановленні рейтингу:", "user_id", userID, "media_id", mediaID, "error", err)
		responseHTTP.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	responseHTTP.JSONRespMessage(w, "Оцінка успішно збережена", http.StatusOK)
}

func (h *InteractionHandler) RemoveRating(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("RemoveRating: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	mediaIDStr := chi.URLParam(r, "mediaID")
	mediaID, err := uuid.Parse(mediaIDStr)
	if err != nil {
		slog.Debug("RemoveRating: некоректний ID медіа:", "mediaIDStr", mediaIDStr, "error", err.Error())
		responseHTTP.JSONError(w, "Некоректний ID медіа", http.StatusBadRequest)
		return
	}

	err = h.service.RemoveRating(r.Context(), userID, mediaID)
	if err != nil {
		if errors.Is(err, domain.ErrRatingNotFound) {
			slog.Debug("RemoveRating: спроба видалити неіснуючу оцінку", "user_id", userID, "media_id", mediaID)
			responseHTTP.JSONError(w, "Оцінка не знайдена", http.StatusNotFound)
			return
		}

		slog.Debug("RemoveRating: помилка при видалені оцінки:", "user_id", userID, "media_id", mediaID, "error", err.Error())
		responseHTTP.JSONError(w, "Не вдалося видалити оцінку", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Оцінка успішно видалена", http.StatusOK)
}
