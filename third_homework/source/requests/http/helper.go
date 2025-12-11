package htttprequests

import (
	"net/http"
)

func CheckRequestMethod(w http.ResponseWriter, r *http.Request, h *Handler, expectedMethod string) bool {
	if r.Method != expectedMethod {
		errorMessage := "Method " + r.Method + " not allowed"
		h.writeError(w, errorMessage, http.StatusMethodNotAllowed)
		return false
	}
	return true
}

func ValidateID(w http.ResponseWriter, h *Handler, id string, field string) bool {
	if id == "" {
		errorMessage := field + " is required"
		h.writeError(w, errorMessage, http.StatusBadRequest)
		return false
	}
	return true
}

func ValidateAmount(w http.ResponseWriter, h *Handler, amount float64) bool {
	if amount <= 0 {
		errorMessage := "amount must be positive"
		h.writeError(w, errorMessage, http.StatusBadRequest)
		return false
	}
	return true
}
