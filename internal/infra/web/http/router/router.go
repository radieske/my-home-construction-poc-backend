package router

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"
)

func New(db *gorm.DB) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	ctx := context.Background()
	// appModule := di.NewLandModule(ctx, db)
	// handler := land.NewHandler(appModule.CreateLandUseCase)

	r.Route("/land", func(r chi.Router) {
		// r.Post("/", handler.CreateLand)
	})

	return r
}
