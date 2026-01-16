package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"log"

	"github.com/ojan208/chirpy/internal/helpers"
)

func CheckReady(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(200)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err := w.Write([]byte("OK"))
	if err != nil {
		log.Fatalf("Error writing to response: %v", err)
	}
}

func ValidateChirp(w http.ResponseWriter, r *http.Request) {
	var bodyData struct {
		Body string `json:"body"`
	}

	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()

	err := decoder.Decode(&bodyData)
	if err != nil {
		helpers.RespondError(w, 500, "Error reading response", err)
		return
	}

	if len(bodyData.Body) > 140 {
		helpers.RespondError(w, 400, "Chirp is too long", nil)
		return
	}

	ogMessage := strings.Split(bodyData.Body, " ")
	for i, word := range ogMessage {
		if checkProfanity(word) {
			ogMessage[i] = "****"
		}
	}

	var successBody struct {
		Cleaned string `json:"cleaned_body"`
	}
	successBody.Cleaned = strings.Join(ogMessage, " ")
	helpers.RespondeJSON(w, 200, successBody)

}

func checkProfanity(word string) bool {
	lower := strings.ToLower(word)
	return lower == "kerfuffle" || lower == "sharbert" || lower == "fornax"
}
