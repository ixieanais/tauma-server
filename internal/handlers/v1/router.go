// Package v1
package v1

import (
	"net/http"

	"tauma-server/internal/repositories"

	"gorm.io/gorm"
)

func RegisterV1Routes(mux *http.ServeMux, db *gorm.DB) {
	noteRepo := repositories.NewNoteRepository(db)
	RegisterNoteRoutes(mux, noteRepo)
}
