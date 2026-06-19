package rest

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"interaction-service/internal/domain"
	"interaction-service/internal/lib/responseHTTP"
	"interaction-service/pkg/middleware"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *InteractionHandler) GetMediaComments(w http.ResponseWriter, r *http.Request) {
	mediaIDStr := chi.URLParam(r, "mediaID")
	mediaID, err := uuid.Parse(mediaIDStr)
	if err != nil {
		slog.Debug("Некоректний ID медіа:", "mediaIDStr", mediaIDStr, "error", err.Error())
		responseHTTP.JSONError(w, "Некоректний ID медіа", http.StatusBadRequest)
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

	paginatedResult, err := h.service.GetCommentsByMediaID(r.Context(), mediaID, page, limit)
	if err != nil {
		slog.Debug("Помилка при отриманні коментарів:", "mediaID", mediaID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при отриманні коментарів", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONResp(w, paginatedResult, http.StatusOK)
}

func (h *InteractionHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)

	input := &domain.CreateCommentInput{}
	err := responseHTTP.DecodeJSONBody(r, input)
	if err != nil {
		slog.Debug("Невірний формат даних:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	comment, err := h.service.CreateComment(r.Context(), userID, input.MediaID, nil, input.Content)
	if err != nil {
		slog.Debug("Не вдалося створити коментар:", "error", err.Error())
		responseHTTP.JSONError(w, "Не вдалося створити коментар", http.StatusInternalServerError)
		return
	}

	resp := domain.CreateCommentResponse{
		Data:    comment,
		Message: "Коментар успішно створено",
	}

	responseHTTP.JSONResp(w, resp, http.StatusCreated)
}

func (h *InteractionHandler) ReplyToComment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)

	parentIDStr := chi.URLParam(r, "commentID")
	parentID, err := uuid.Parse(parentIDStr)
	if err != nil {
		slog.Debug("Некоректний ID батьківського коментаря:", "parentIDStr", parentIDStr)
		responseHTTP.JSONError(w, "Некоректний ID батьківського коментаря", http.StatusBadRequest)
		return
	}

	input := &domain.ReplyCommentInput{}
	err = responseHTTP.DecodeJSONBody(r, input)
	if err != nil {
		slog.Debug("Невірний формат даних:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	comment, err := h.service.ReplyToComment(r.Context(), userID, parentID, input.Content)
	if err != nil {
		if errors.Is(err, domain.ErrParrentCommentNotFound) {
			slog.Debug("Батьківський коментар не знайдено:", "error", err.Error())
			responseHTTP.JSONError(w, "Батьківський коментар не знайдено", http.StatusBadRequest)
			return
		}
		slog.Debug("Не вдалося створити коментар:", "error", err.Error())
		responseHTTP.JSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := domain.CreateCommentResponse{
		Data:    comment,
		Message: "Відповідь на коментар успішно створено",
	}

	responseHTTP.JSONResp(w, resp, http.StatusCreated)
}

func (h *InteractionHandler) UpdateComment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)

	commentIDStr := chi.URLParam(r, "commentID")
	commentID, err := uuid.Parse(commentIDStr)
	if err != nil {
		slog.Debug("Некоректний ID коментаря:", "commentIDStr", commentIDStr, "error", err.Error())
		responseHTTP.JSONError(w, "Некоректний ID коментаря", http.StatusBadRequest)
		return
	}

	input := &domain.UpdateCommentInput{}
	err = responseHTTP.DecodeJSONBody(r, input)
	if err != nil {
		slog.Debug("Невірний формат даних", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	err = h.service.UpdateComment(r.Context(), userID, commentID, input.Content)
	if err != nil {
		if errors.Is(err, domain.ErrInsufficientPermisions) {
			slog.Debug("Недостатні права для редагування коментаря:", "error", err.Error())
			responseHTTP.JSONError(w, "Недостатні права для редагування коментаря", http.StatusForbidden)
			return
		}
		slog.Debug("Помилка при оновленні коментаря:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при оновленні коментаря", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Коментар успішно оновлено", http.StatusOK)
}

func (h *InteractionHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)

	commentIDStr := chi.URLParam(r, "commentID")
	commentID, err := uuid.Parse(commentIDStr)
	if err != nil {
		slog.Debug("Некоректний ID коментаря:", "error", err.Error())
		responseHTTP.JSONError(w, "Некоректний ID коментаря", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteComment(r.Context(), userID, commentID)
	if err != nil {
		if errors.Is(err, domain.ErrInsufficientPermisions) {
			slog.Debug("Недостатні права для видалення коментаря:", "error", err.Error())
			responseHTTP.JSONError(w, "Недостатні права для видалення цього коментаря", http.StatusForbidden)
			return
		}
		slog.Debug("Помилка при видаленні коментаря:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при видаленні коментаря", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Коментар успішно видалено", http.StatusOK)
}
