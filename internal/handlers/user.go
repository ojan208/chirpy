package handlers

import (
	"encoding/json"
	"github.com/ojan208/chirpy/internal/helpers"
	"net/http"

	"github.com/ojan208/chirpy/internal/types"
)

func CreateUser(cfg *types.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var bodyParam types.UserRegister

		decoder := json.NewDecoder(r.Body)
		defer r.Body.Close()

		err := decoder.Decode(&bodyParam)
		if err != nil {
			helpers.RespondError(w, 500, "error reading request", err)
			return
		}

		if len(bodyParam.Email) < 5 {
			helpers.RespondError(w, 400, "invalid email length", nil)
			return
		}

		user, err := cfg.DB.CreateUser(r.Context(), bodyParam.Email)
		if err != nil {
			helpers.RespondError(w, 400, "Error saving to database", err)
			return
		}

		helpers.RespondeJSON(w, 201, user)
	}
}
