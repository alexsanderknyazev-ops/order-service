package route

import (
	"net/http"
	"order-service/handler"
	"time"

	"github.com/go-chi/chi/v5"
)

func Route() *chi.Mux {

	r := chi.NewRouter()

	r.Route("/order", func(r chi.Router) {
		r.Get("/health", healthCheck)
		r.Post("/create/{email}/{nameItem}", handler.CreateOrder)
	})
	return r
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok", "timestamp": "` + time.Now().Format(time.RFC3339) + `"}`))
}
