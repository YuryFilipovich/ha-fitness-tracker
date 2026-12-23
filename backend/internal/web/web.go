// Package web holds the JSON helpers shared by all API handlers.
package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"log"
	"net/http"
	"strconv"
	"strings"
)

const maxBody = 1 << 20

// JSON writes v with the given status.
func JSON(w http.ResponseWriter, status int, v any) {
	body, err := encode(v)
	if err != nil {
		log.Printf("write response: %v", err)
		status, body = http.StatusInternalServerError, []byte(`{"error":"Something went wrong."}`)
	}
	send(w, status, body)
}

// JSONIfChanged answers like JSON, or with 304 and no body if the page says in
// If-None-Match that it already has this answer. Pages that stay open ask every
// minute, and Home Assistant compresses every body it passes on.
func JSONIfChanged(w http.ResponseWriter, r *http.Request, v any) {
	body, err := encode(v)
	if err != nil {
		ServerError(w, err)
		return
	}
	hash := fnv.New128a()
	hash.Write(body)
	tag := fmt.Sprintf(`"%x"`, hash.Sum(nil))
	w.Header().Set("ETag", tag)
	// A proxy that compresses may mark the tag as weak.
	if strings.TrimPrefix(r.Header.Get("If-None-Match"), "W/") == tag {
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNotModified)
		return
	}
	send(w, http.StatusOK, body)
}

func encode(v any) ([]byte, error) {
	var b bytes.Buffer
	err := json.NewEncoder(&b).Encode(v)
	return b.Bytes(), err
}

// send states the length, because Home Assistant handles answers of unknown
// length less efficiently.
func send(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		log.Printf("write response: %v", err)
	}
}

// StatusElsewhere says that something the app depends on failed, not the app. It is not
// a 502 or 503, because Home Assistant and other servers on the way to the browser give
// those when the app is stopped, and may put their own page in place of the message.
const StatusElsewhere = http.StatusFailedDependency

// Error writes {"error": msg}. The message is shown to the person as is.
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": msg})
}

// ServerError logs err and answers with a general message. A page that was closed or moved
// on before its answer was ready is no error, and nobody is left to answer.
func ServerError(w http.ResponseWriter, err error) {
	if errors.Is(err, context.Canceled) {
		return
	}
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
