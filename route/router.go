package route

import (
	"encoding/json"
	"net/http"
	"order-service/handler"
	"time"

	"github.com/go-chi/chi/v5"
)

func Route() *chi.Mux {
	r := chi.NewRouter()

	r.Route("/order", func(r chi.Router) {
		r.Get("/health", healthCheck)

		// HTTP версия (старая)
		r.Post("/create/{email}/{nameItem}", handler.CreateOrder)
		r.Post("/create_orders/{email}/{nameItem}", handler.CreateOrder)

		// GRPC версия (новая)
		r.Post("/create_grpc/{email}/{nameItem}", handler.CreateOrderGRPC)

		// Тестовый эндпоинт для сравнения
		r.Post("/compare/{email}/{nameItem}", func(w http.ResponseWriter, r *http.Request) {
			email := chi.URLParam(r, "email")
			nameItem := chi.URLParam(r, "nameItem")

			// Можно сделать оба вызова и сравнить результаты
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"message":       "Compare HTTP vs GRPC",
				"email":         email,
				"item":          nameItem,
				"http_endpoint": "/order/create/" + email + "/" + nameItem,
				"grpc_endpoint": "/order/create_grpc/" + email + "/" + nameItem,
			})
		})
	})
	return r
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok", "timestamp": "` + time.Now().Format(time.RFC3339) + `"}`))
}
