package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/ojan208/chirpy/internal/auth"
	"github.com/ojan208/chirpy/internal/database"
	"github.com/ojan208/chirpy/internal/helpers"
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

		//if len(bodyParam.Password) < 8 {
		//	helpers.RespondError(w, 400, "Password is not strong enough", nil)
		//	return
		//}

		hashedPass, err := auth.HashPassword(bodyParam.Password)
		if err != nil {
			helpers.RespondError(w, 500, "Error creating user", err)
		}

		user, err := cfg.DB.CreateUser(r.Context(), database.CreateUserParams{
			Email:    bodyParam.Email,
			Password: hashedPass,
		})
		if err != nil {
			helpers.RespondError(w, 400, "Error saving to database", err)
			return
		}
		user.Password = ""

		helpers.RespondeJSON(w, 201, user)
	}
}

func Login(cfg *types.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var bodyParam types.UserLogin

		decoder := json.NewDecoder(r.Body)
		defer r.Body.Close()

		err := decoder.Decode(&bodyParam)
		if err != nil {
			helpers.RespondError(w, 500, "error fetching data", err)
			return
		}

		userCred, err := cfg.DB.GetUserCredentials(r.Context(), bodyParam.Email)
		if err != nil {
			helpers.RespondError(w, 500, "error fetching data", err)
			return
		}

		if userCred.Email == "" {
			helpers.RespondError(w, 404, "user not found", nil)
			return
		}

		passwordCheck, err := auth.CheckPassword(bodyParam.Password, userCred.Password)
		if err != nil {
			helpers.RespondError(w, 500, "internal error", err)
			return
		}

		if !passwordCheck {
			helpers.RespondError(w, 401, "incorrect email or password", nil)
			return
		}

		token, err := auth.MakeJWT(
			userCred.ID,
			cfg.Secret,
			3600,
		)

		refreshToken, err := auth.MakeRefreshToken()
		if err != nil {
			helpers.RespondError(w, 500, "internal error", err)
		}
		_, err = cfg.DB.CreateRefreshToken(
			r.Context(),
			database.CreateRefreshTokenParams{
				Token:     refreshToken,
				ExpiresAt: time.Now().Add(1440 * time.Hour),
				UserID:    userCred.ID,
			},
		)
		if err != nil {
			helpers.RespondError(w, 500, "internal errors", err)
			return
		}

		userCred.Password = ""
		returnUser := types.UserLoginResponse{
			User:         userCred,
			Token:        token,
			RefreshToken: refreshToken,
		}

		helpers.RespondeJSON(w, 200, returnUser)

	}
}
