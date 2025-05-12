package api

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

func loggingMiddleware(logger *log.Logger) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			next.ServeHTTP(w, r)

			logger.Printf(
				"%s %s %s %v",
				r.Method,
				r.RequestURI,
				r.RemoteAddr,
				time.Since(start),
			)
		})
	}
}

func NewRouter(store eventStoreInterface, logger *log.Logger) http.Handler {
	router := mux.NewRouter()

	eventHandler := NewEventHandler(store, logger)

	router.Use(loggingMiddleware(logger))

	router.HandleFunc("/events", eventHandler.CreateEvent).Methods("POST")
	router.HandleFunc("/events", eventHandler.GetEvents).Methods("GET")
	router.HandleFunc("/health", eventHandler.HealthCheck).Methods("GET")

	return router
}
