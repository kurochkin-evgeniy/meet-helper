// internal/adapters/http/server.go
package http

import (
	"net/http"

	"meet-helper/internal/application"
	"meet-helper/internal/config"
	"meet-helper/internal/domain"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(app *application.App, apiKeyRepo domain.ApiKeyRepository, cfg *config.Config) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register", registerHandler(app))

		r.Group(func(r chi.Router) {
			r.Use(AuthMiddleware(apiKeyRepo))
			r.Get("/meetings", listHandler(app))
			r.Post("/meetings", uploadHandler(app, cfg))
			r.Get("/meetings/{id}", getHandler(app))
			r.Get("/meetings/{id}/status", statusHandler(app))
			r.Post("/meetings/{id}/chat", chatHandler(app))
			r.Post("/meetings/{id}/retry", retryHandler(app))
			r.Delete("/meetings/{id}", deleteHandler(app))
			r.Get("/search", searchHandler(app))
		})
	})

	return r
}
