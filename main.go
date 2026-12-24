package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const mssg = "Failed to perform the required action. Please report the error to the service provider."

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("/todos", todo)
	mux.HandleFunc("/todos/{id}", todoid)
	mux.HandleFunc("/", welcome)

	serverlog := loggingMiddleware(mux)

	server := &http.Server{
		Addr:              "localhost:8080",
		Handler:           serverlog,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	errCh := make(chan error, 1)

	go func() {
		log.Println("The server started running.......")
		errCh <- server.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	select {
	case sig := <-stop:
		log.Println("Shutdown signal received:", sig)

	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Println("Server error:", err)
		}
		return
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	log.Println("Starting graceful shutdown.....")

	shutErr := server.Shutdown(ctx)

	if shutErr != nil {
		log.Println("Graceful shutdown failed:", shutErr)

		closeErr := server.Close()

		if closeErr != nil {
			log.Println("Forces shutdown failed:", closeErr)
		}
	}

	err := <-errCh

	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Println("Server stopped with an unexpected error:", err)
	}

	log.Println("Server Exited")

}
