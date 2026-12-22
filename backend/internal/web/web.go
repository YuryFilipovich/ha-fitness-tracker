// Package web holds the JSON helpers shared by all API handlers.
package web

import (
	"encoding/json"
	"log"
	"net/http"
)

const maxBody = 1 << 20

// JSON writes v with the given status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

// Error writes {"error": msg}. The message is shown to the person as is.
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": msg})
}

// ServerError logs err and answers with a general message.
func ServerError(w http.ResponseWriter, err error) {
	log.Printf("server error: %v", err)
	Error(w, http.StatusInternalServerError, "Something went wrong. The app log has the details.")
}

// Decode reads the JSON body into v. On failure it answers 400 and returns false.
func Decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		Error(w, http.StatusBadRequest, "The request could not be read: "+err.Error())
		return false
	}
	return true
}
