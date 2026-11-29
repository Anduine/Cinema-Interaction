package server

import (
	"log/slog"
	"net/http"

	"interaction-service/internal/delivery/rest"
	"interaction-service/internal/lib/responseHTTP"
	"interaction-service/pkg/jwt"
	mw "interaction-service/pkg/middleware"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

func NewRouter(h *rest.InteractionHandler, jwtManager *jwt.Manager, internalAPIKey string) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	r.Route("/api/v1/interaction", func(r chi.Router) {

		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			responseHTTP.JSONRespMessage(w, "Healthy", http.StatusOK)
		})

		r.Get("/media/{mediaID}/comments", h.GetMediaComments)
		r.Get("/media/{mediaID}/ratings/average", h.GetMediaAverageRating)

		r.Route("/users/{targetUsername}", func(userRouter chi.Router) {
			userRouter.Get("/profile", h.GetPublicProfile)
			// userRouter.Get("/favorites", h.GetPublicFavorites)
		})

		r.Group(func(protected chi.Router) {
			protected.Use(mw.AuthMiddleware(jwtManager))

			protected.Route("/my-profile", func(profile chi.Router) {
				profile.Get("/", h.GetProfile)
				profile.Put("/", h.UpdateProfile)

				profile.Put("/avatar", h.UploadAvatar)
				profile.Delete("/avatar", h.DeleteAvatar)
			})

			protected.Route("/lists", func(lists chi.Router) {
				lists.Get("/status/{mediaID}", h.GetListsStatus)

				lists.Get("/watch-later", h.GetWatchLater)
				lists.Post("/watch-later", h.AddToWatchLater)
				lists.Delete("/watch-later/{mediaID}", h.RemoveFromWatchLater)

				lists.Get("/favorites", h.GetFavorites)
				lists.Post("/favorites", h.AddToFavorites)
				lists.Delete("/favorites/{mediaID}", h.RemoveFromFavorites)
			})

			protected.Route("/history", func(history chi.Router) {
				history.Get("/", h.GetHistory)
				history.Delete("/{mediaID}", h.RemoveFromHistory)

				history.Get("/progress", h.GetProgress)
				history.Put("/progress", h.UpdateProgress)
			})

			protected.Route("/media/{mediaID}/ratings", func(ratings chi.Router) {
				ratings.Get("/me", h.GetMyRating)
				ratings.Put("/", h.SetRating)
				ratings.Delete("/", h.RemoveRating)
			})

			protected.Route("/comments", func(comments chi.Router) {
				comments.Post("/", h.CreateComment)

				comments.Put("/{commentID}", h.UpdateComment)
				comments.Delete("/{commentID}", h.DeleteComment)

				comments.Post("/{commentID}/replies", h.ReplyToComment)
			})
		})

		r.Route("/internal", func(internal chi.Router) {
			internal.Use(mw.InternalAuthMiddleware(internalAPIKey))

			internal.Post("/profiles", h.CreateUserProfile)
		})

		r.Route("/admin", func(admin chi.Router) {
			admin.Use(mw.AuthMiddleware(jwtManager))
			admin.Use(mw.AdminOnlyMiddleware)

			admin.Route("/users", func(users chi.Router) {
				users.Get("/", h.GetUsersList)
				users.Put("/", h.UpdateUser)
				users.Delete("/{userID}", h.DeleteUser)
			})
		})

	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		responseHTTP.JSONRespMessage(w, "Healthy", http.StatusOK)
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("Маршрут не знайдено:", "method", r.Method, "path", r.URL.Path)
		responseHTTP.JSONError(w, "Маршрут не знайдено", http.StatusNotFound)
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("Заборонений метод:", "method", r.Method, "path", r.URL.Path)
		responseHTTP.JSONError(w, "Заборонений метод", http.StatusMethodNotAllowed)
	})

	return r
}
