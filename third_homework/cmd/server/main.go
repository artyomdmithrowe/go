package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	htttprequests "third_homework/source/requests/http"
	"third_homework/source/service"
	storage "third_homework/source/storage"
)

func main() {
	storage := storage.NewStorage()
	service := service.NewService(storage)

	port := os.Getenv("HTTP_PORT")
	if port == "" {
		port = "8080"
	}

	handler := htttprequests.NewHandler(service)
	router := handler.InitRoutes()

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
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
