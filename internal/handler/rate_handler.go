package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"bank-api/internal/service"
)

type RateHandler struct {
	service *service.CBRService
}

func NewRateHandler(s *service.CBRService) *RateHandler {
	return &RateHandler{service: s}
}

func (h *RateHandler) GetRate(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rate, err := h.service.GetKeyRate(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]float64{
		"key_rate": rate,
	})
}