// Package services
package services

import "errors"

var (
	ErrInvalidNoteName = errors.New("note name cannot be empty")
	ErrNoteNotFound    = errors.New("note not found")
)
