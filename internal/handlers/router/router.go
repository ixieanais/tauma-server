// Package router
package router

import (
	"net/http"

	"tauma-server/internal/handlers"
	v1 "tauma-server/internal/handlers/v1"

	"gorm.io/gorm"
)

func New(db *gorm.DB) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.HealthCheck)

	v1.RegisterV1Routes(mux, db)

	return mux
}
