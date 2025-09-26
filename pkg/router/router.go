package router

import (
	"dns-cert-api/pkg/handler"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)


func SetupRouter(ah *handler.AnalysisHandler) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("API respondendo normalmente"))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/analyze", ah.Analyze)
		r.Get("/history/{target}", ah.GetHistory)
		r.Get("/analysis/{id}", ah.GetById)
	})

	return r

}