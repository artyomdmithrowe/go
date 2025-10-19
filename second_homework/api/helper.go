package server

import "net/http"

type DecodeRequest struct {
	InputString string `json:"inputString"`
}

type DecodeResponse struct {
	OutputString string `json:"outputString"`
}

func Check(w http.ResponseWriter, r *http.Request, requestType string) bool {
	if r.Method != requestType {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return false
	}

	return true
}

func Run() {
	main()
}
