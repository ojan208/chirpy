package helpers

import (
	"encoding/json"
	"log"
	"net/http"
)

func RespondError(w http.ResponseWriter, code int, msg string, err error) {
	if err != nil {
		log.Println(err)
	}

	if code > 499 {
		log.Printf("Responding with 500 error: %s\n", msg)
	}

	type errorRespond struct {
		Error string `json:"error"`
	}

	RespondeJSON(w, code, errorRespond{
		Error: msg,
	})
}

func RespondeJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Add("Content-Type", "application/json")
	respondData, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling JSON: %v\n", err)
		w.WriteHeader(500)
		return
	}

	w.WriteHeader(code)
	w.Write(respondData)
}
