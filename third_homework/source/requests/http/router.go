package htttprequests

import (
	"net/http"
)

func (h *Handler) InitRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/deposit", h.Deposit)
	mux.HandleFunc("/api/v1/transfer", h.Transfer)
	mux.HandleFunc("/api/v1/balance/", h.GetBalance)

	mux.HandleFunc("/health", h.HealthCheck)

	return mux
}
