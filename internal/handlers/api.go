package handlers

import (
	"github.com/go-chi/chi"
	chimiddle "github.com/go-chi/chi/middleware"
	"github.com/jmoc3/API-with-go/internal/middleware"
)

func Handler(r *chi.Mux) {
	// Global middleware 
	r.Use(chimiddle.StripSlashes)

	r.Route("/accout", func(router chi.Router) {

		// Middleware for /account route
		router.Use(middleware.Authorization)
		
		router.Get("/coins", GetCoinBalance)
	})
} 