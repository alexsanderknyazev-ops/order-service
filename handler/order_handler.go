package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"order-service/service"

	"github.com/go-chi/chi/v5"
)

func CreateOrder(w http.ResponseWriter, r *http.Request) {
	email := chi.URLParam(r, "email")
	if email == "" {
		http.Error(w, "Email is required", http.StatusBadRequest)
		return
	}

	nameItem := chi.URLParam(r, "nameItem")
	if nameItem == "" {
		http.Error(w, "NameItem is required", http.StatusBadRequest)
		return
	}

	log.Printf("Creating order for email: %s, item: %s", email, nameItem)

	user, weapon, armor, reserv, err := service.CreateOrder(email, nameItem)
	if err != nil {
		log.Printf("Error creating order: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Создаем структуру для ответа
	response := map[string]interface{}{
		"user":   user,
		"weapon": weapon,
		"armor":  armor,
		"reserv": reserv,
		"status": "order_created",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
