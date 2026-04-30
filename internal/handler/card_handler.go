package handler

import (
	"encoding/json"
	"net/http"

	"bank-api/internal/service"
)

type CardHandler struct {
	service *service.CardService
}

func NewCardHandler(s *service.CardService) *CardHandler {
	return &CardHandler{service: s}
}

func (h *CardHandler) CreateCard(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	var req struct {
		AccountID int `json:"account_id"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	card, err := h.service.CreateCard(userID, req.AccountID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(card)
}