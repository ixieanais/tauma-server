// Package httputil
package httputil

import (
	"encoding/json"
	"net/http"
)

type HTTPError struct {
	Detail string `json:"detail"`
}

func WriteError(w http.ResponseWriter, detail string, status int) {
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(HTTPError{Detail: detail})
}
