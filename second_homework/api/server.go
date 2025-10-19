package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const version = "v1.0.0"

func versionHandler(w http.ResponseWriter, r *http.Request) {
	if !Check(w, r, http.MethodGet) {
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprint(w, version)
}

func decodeHandler(w http.ResponseWriter, r *http.Request) {
	if !Check(w, r, http.MethodPost) {
		return
	}

	var req DecodeRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	decoded, err := base64.StdEncoding.DecodeString(req.InputString)
	if err != nil {
		http.Error(w, "Invalid base64 string", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(
		DecodeResponse{
			OutputString: string(decoded),
		})
}

func hardOpHandler(w http.ResponseWriter, r *http.Request) {
	if !Check(w, r, http.MethodGet) {
		return
	}

	sleepTime := rand.Intn(11) + 10
	time.Sleep(time.Duration(sleepTime) * time.Second)

	statusCodes := []int{
		http.StatusOK,
		http.StatusInternalServerError,
	}

	statusCode := statusCodes[rand.Intn(len(statusCodes))]

	w.WriteHeader(statusCode)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/version", versionHandler)
	mux.HandleFunc("/decode", decodeHandler)
	mux.HandleFunc("/hard-op", hardOpHandler)

	server := &http.Server{
		Addr:    ":9090",
		Handler: mux,
	}

	exit := make(chan os.Signal, 1)
	signal.Notify(exit, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Starting custom server at port %s", server.Addr[1:])
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	<-exit
	log.Println("Server is shutting down...")

	currentContext, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	err := server.Shutdown(currentContext)
	if err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	log.Println("Server stopped")
}
