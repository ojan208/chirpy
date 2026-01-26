package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/ojan208/chirpy/internal/auth"
	"github.com/ojan208/chirpy/internal/database"
	"github.com/ojan208/chirpy/internal/helpers"
	"github.com/ojan208/chirpy/internal/types"

	"github.com/google/uuid"
)

func CreateChirps(cfg *types.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			helpers.RespondError(w, 401, "Unauthorized Access", err)
			return
		}

		userId, err := auth.ValidateJWT(authToken, cfg.Secret)
		if err != nil {
			helpers.RespondError(w, 401, "Unauthorized Access", err)
			return
		}

		var bodyParam database.CreateChirpParams

		decoder := json.NewDecoder(r.Body)
		defer r.Body.Close()
		err = decoder.Decode(&bodyParam)
		if err != nil {
			helpers.RespondError(w, 500, "error reading request", err)
			return
		}

		bodyParam.UserID = userId

		if len(bodyParam.Body) > 140 {
			helpers.RespondError(w, 400, "Chirp is too long", nil)
			return
		}

		ogMessage := strings.Split(bodyParam.Body, " ")
		for i, word := range ogMessage {
			if checkProfanity(word) {
				ogMessage[i] = "****"
			}
		}

		validatedMessage := strings.Join(ogMessage, " ")
		chirp, err := cfg.DB.CreateChirp(r.Context(), database.CreateChirpParams{Body: validatedMessage, UserID: bodyParam.UserID})
		if err != nil {
			helpers.RespondError(w, 500, "error saving to database", err)
			return
		}

		helpers.RespondeJSON(w, 201, chirp)
	}
}

func checkProfanity(word string) bool {
	lower := strings.ToLower(word)
	return lower == "kerfuffle" || lower == "sharbert" || lower == "fornax"
}

func GetChrips(cfg *types.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chirps, err := cfg.DB.GetAllChirps(r.Context())
		if err != nil {
			helpers.RespondError(w, 500, "error fetching data", err)
		}

		helpers.RespondeJSON(w, 200, chirps)
	}
}

func GetChirpById(cfg *types.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chirpId, err := uuid.Parse(r.PathValue("chirpID"))
		if err != nil {
			helpers.RespondError(w, 500, "invalid chirp id", err)
			return
		}

		chirp, err := cfg.DB.GetChirpById(r.Context(), chirpId)
		if err != nil {
			helpers.RespondError(w, 404, "error fetching data", err)
			return
		}

		helpers.RespondeJSON(w, 200, chirp)
	}
}
