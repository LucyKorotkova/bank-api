package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"bank-api/internal/service"
)

type CreditHandler struct {
	service *service.CreditService
}

func NewCreditHandler(s *service.CreditService) *CreditHandler {
	return &CreditHandler{service: s}
}

func (h *CreditHandler) CreateCredit(w http.ResponseWriter, r *http.Request) {

	userIDStr := r.Context().Value("userID").(string)
	userID, _ := strconv.Atoi(userIDStr)

	var req struct {
		Principal float64 `json:"principal"`
		Rate      float64 `json:"rate"`
		Months    int     `json:"months"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, "invalid request", http.StatusBadRequest)
		return
	}

	credit, err := h.service.CreateCredit(userID, req.Principal, req.Rate, req.Months)
	if err != nil {
		JSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(credit)
}