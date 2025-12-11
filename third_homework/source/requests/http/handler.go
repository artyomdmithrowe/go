package htttprequests

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"third_homework/source/domain"
	"third_homework/source/service"
)

type Handler struct {
	service *service.Service
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{service: service}
}

type DepositRequest struct {
	UserID string  `json:"user_id"`
	Amount float64 `json:"amount"`
}

type TransferRequest struct {
	FromUserID string  `json:"from_user_id"`
	ToUserID   string  `json:"to_user_id"`
	Amount     float64 `json:"amount"`
}

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func (h *Handler) Deposit(w http.ResponseWriter, r *http.Request) {
	if !CheckRequestMethod(w, r, h, http.MethodPost) {
		return
	}

	var req DepositRequest
	err := h.decodeJSON(r.Body, &req)
	if err != nil {
		h.writeError(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if !ValidateID(w, h, req.UserID, "user_id") || !ValidateAmount(w, h, req.Amount) {
		return
	}

	balance, err := h.service.Deposit(req.UserID, req.Amount)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, Response{
		Success: true,
		Data:    balance,
	}, http.StatusOK)
}

func (h *Handler) Transfer(w http.ResponseWriter, r *http.Request) {
	if !CheckRequestMethod(w, r, h, http.MethodPost) {
		return
	}

	var req TransferRequest
	err := h.decodeJSON(r.Body, &req)
	if err != nil {
		h.writeError(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if !ValidateID(w, h, req.FromUserID, "from_user_id") || !ValidateID(w, h, req.ToUserID, "to_user_id") || !ValidateAmount(w, h, req.Amount) {
		return
	}

	err = h.service.Transfer(req.FromUserID, req.ToUserID, req.Amount)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, Response{
		Success: true,
		Data: map[string]string{
			"message": "Transfer completed successfully",
		},
	}, http.StatusOK)
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	if !CheckRequestMethod(w, r, h, http.MethodGet) {
		return
	}

	userID := extractUserIDFromPath(r.URL.Path)
	if !ValidateID(w, h, userID, "user_id") {
		return
	}

	balance, err := h.service.GetBalance(userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, Response{
		Success: true,
		Data:    balance,
	}, http.StatusOK)
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	if !CheckRequestMethod(w, r, h, http.MethodGet) {
		return
	}

	h.writeJSON(w, Response{
		Success: true,
		Data: map[string]interface{}{
			"status":  "ok",
			"service": "balance-service",
			"version": "1.0.0",
		},
	}, http.StatusOK)
}

func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch err {
	case domain.ErrorInsufficientFunds:
		h.writeError(w, err.Error(), http.StatusBadRequest)
	case domain.ErrorSelfTransfer:
		h.writeError(w, err.Error(), http.StatusBadRequest)
	case domain.ErrorNegativeAmount:
		h.writeError(w, err.Error(), http.StatusBadRequest)
	case domain.ErrorUserNotFound:
		h.writeError(w, err.Error(), http.StatusNotFound)
	case domain.ErrorUserAlreadyExists:
		h.writeError(w, err.Error(), http.StatusBadRequest)
	default:
		h.writeError(w, "Internal server error", http.StatusInternalServerError)
	}
}

func (h *Handler) decodeJSON(body io.ReadCloser, v interface{}) error {
	defer body.Close()
	return json.NewDecoder(body).Decode(v)
}

func (h *Handler) writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) writeError(w http.ResponseWriter, message string, statusCode int) {
	h.writeJSON(w, Response{
		Success: false,
		Error:   message,
	}, statusCode)
}

func extractUserIDFromPath(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) >= 2 {
		return parts[len(parts)-1]
	}
	return ""
}
