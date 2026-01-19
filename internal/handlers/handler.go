package handlers

import (
	"net/http"

	"log"
)

func CheckReady(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(200)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err := w.Write([]byte("OK"))
	if err != nil {
		log.Fatalf("Error writing to response: %v", err)
	}
}
