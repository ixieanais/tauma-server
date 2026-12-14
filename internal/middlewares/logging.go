// Package middlewares
package middlewares

import (
	"net/http"

	"charm.land/log/v2"
)

type StatusRecorder struct {
	http.ResponseWriter
	StatusCode int
}

func (r *StatusRecorder) WriteHeader(code int) {
	r.StatusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &StatusRecorder{ResponseWriter: w, StatusCode: http.StatusOK}

		next.ServeHTTP(rec, r)

		log.Info(
			"HTTP",
			"method", r.Method,
			"status", rec.StatusCode,
			"url", r.URL,
		)
	})
}
