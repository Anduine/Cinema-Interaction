package rest

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"slices"

	"interaction-service/internal/domain"
	"interaction-service/internal/lib/responseHTTP"
	"interaction-service/pkg/middleware"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *InteractionHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("GetProfile: отказ у доступі:", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	profile, err := h.service.GetPrivateProfile(r.Context(), userID)
	if err != nil {
		if errors.Is(err, domain.ErrProfileNotFound) {
			slog.Debug("GetProfile: профіль не знайдено", "user_id", userID)
			responseHTTP.JSONError(w, "Профіль не знайдено", http.StatusNotFound)
			return
		}

		slog.Debug("GetProfile: помилка при отриманні профілю:", "user_id", userID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка отримання профіля", http.StatusInternalServerError)
		return
	}

	resp := &domain.UserProfileResponse{
		Data: profile,
	}

	responseHTTP.JSONResp(w, resp, http.StatusOK)
}

func (h *InteractionHandler) GetPublicProfile(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")

	profile, err := h.service.GetPublicProfile(r.Context(), username)
	if err != nil {
		slog.Debug("GetPublicProfile: помилка при отриманні профілю:", "username", username, "error", err.Error())
	}

	resp := &domain.UserProfileResponse{
		Data: profile,
	}

	responseHTTP.JSONResp(w, resp, http.StatusOK)
}

func (h *InteractionHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("UpdateProfile: отказ у доступі", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	input := &domain.UserProfile{}

	if err := responseHTTP.DecodeJSONBody(r, &input); err != nil {
		slog.Debug("UpdateProfile: невірний JSON тіло запиту:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	err := h.service.UpdateProfile(r.Context(), userID, input)
	if err != nil {
		slog.Debug("UpdateProfile: помилка при оновленні профілю:", "user_id", userID, "error", err.Error())
		responseHTTP.JSONError(w, "Не вдалось оновити профіль", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Профіль успішно оновлено", http.StatusOK)
}

func (h *InteractionHandler) UploadAvatar(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("UploadAvatar: отказ у доступі", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 5*1024*1024)

	file, fileHeader, err := r.FormFile("avatar")
	if err != nil {
		slog.Debug("UploadAvatar: помилка отримання файлу з форми:", "error", err.Error())
		responseHTTP.JSONError(w, "Не вдалося прочитати файл аватара", http.StatusBadRequest)
		return
	}
	defer file.Close()

	fileData, err := io.ReadAll(file)
	if err != nil {
		slog.Debug("UploadAvatar: помилка читання файлу:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при обробці файлу", http.StatusInternalServerError)
		return
	}

	contentType := fileHeader.Header.Get("Content-Type")

	allowedTypes := []string{"image/jpg", "image/jpeg", "image/png", "image/webp"}

	if !slices.Contains(allowedTypes, contentType) {
		slog.Debug("UploadAvatar: невірний формат файлу:", "content_type", contentType)
		responseHTTP.JSONError(w, "Невірний формат файлу", http.StatusBadRequest)
		return
	}

	fileExtension := filepath.Ext(fileHeader.Filename)

	avatarURL, err := h.service.UploadAvatar(r.Context(), userID, fileData, contentType, fileExtension)
	if err != nil {
		slog.Debug("UploadAvatar: помилка при завантаженні аватару:", "user_id", userID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при збережені аватару", http.StatusInternalServerError)
		return
	}

	resp := domain.AvatarCreatedResponse{
		Data: avatarURL,
	}

	responseHTTP.JSONResp(w, resp, http.StatusOK)
}

func (h *InteractionHandler) DeleteAvatar(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromRequest(r)
	if userID == uuid.Nil {
		slog.Debug("UpdateProfile: отказ у доступі", "userID", userID)
		responseHTTP.JSONError(w, "Не авторизовано", http.StatusUnauthorized)
		return
	}

	err := h.service.DeleteAvatar(r.Context(), userID)
	if err != nil {
		slog.Debug("DeleteAvatar: помилка при видаленні аватару:", "user_id", userID, "error", err.Error())
		responseHTTP.JSONError(w, "Не вдалося видалити аватар", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Аватар успішно видалено", http.StatusOK)
}
