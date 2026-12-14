// Package router
package router

import (
	"net/http"

	v1 "tauma-server/internal/handlers/v1"

	"gorm.io/gorm"
)

func New(db *gorm.DB) *http.ServeMux {
	mux := http.NewServeMux()

	v1.RegisterV1Routes(mux, db)

	return mux
}
