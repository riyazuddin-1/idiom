// cmd/auth/main.go
package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"idiom-api-services/api/auth/config"
	"idiom-api-services/api/auth/handlers"
	api "idiom-api-services/api/auth/routes"
	"idiom-api-services/packages/middleware"
	web "idiom-api-services/web/auth/routes"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	if err := config.Initialize(ctx); err != nil {
		log.Fatal(err)
	}
	defer config.Close()

	mux := http.NewServeMux()

	// API v1 subrouter
	apiMux := http.NewServeMux()
	api.Mount(apiMux)

	webMux := http.NewServeMux()
	web.Mount(webMux)

	apiHandler := middleware.CORS(config.CORSAllowedOrigins)(http.StripPrefix("/api/v1", apiMux))
	mux.Handle("/api/v1/", apiHandler)
	mux.Handle("/", webMux)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.Handle(
		"GET /.well-known/jwks.json",
		handlers.NewJWKSHandler(),
	)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
		BaseContext: func(_ net.Listener) context.Context {
			return ctx
		},
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Println("Server listening on :8080")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			log.Printf("Server error: %v", err)
		}
	case <-ctx.Done():
		stop()
		log.Println("Shutting down server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Graceful shutdown failed, forcing close: %v", err)
			_ = server.Close()
		}
		<-errCh
	}
}
