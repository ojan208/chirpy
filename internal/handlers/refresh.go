package handlers

import (
	"net/http"
	"time"

	"github.com/ojan208/chirpy/internal/auth"
	"github.com/ojan208/chirpy/internal/helpers"
	"github.com/ojan208/chirpy/internal/types"
)

func RefreshAccessToken(cfg *types.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		refreshToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			helpers.RespondError(w, 401, "Unauthorized Access", err)
			return
		}

		checkToken, err := cfg.DB.GetRefreshToken(r.Context(), refreshToken)
		if err != nil {
			helpers.RespondError(w, 401, "Unauthorized Access", err)
			return
		}

		if time.Now().After(checkToken.ExpiresAt) || checkToken.RevokedAt.Valid {
			helpers.RespondError(w, 401, "Unauthorized Access", err)
			return
		}

		userId, err := cfg.DB.GetUserIDFromRefreshToken(r.Context(), refreshToken)

		newToken, err := auth.MakeJWT(
			userId,
			cfg.Secret,
			time.Duration(1440*time.Hour),
		)
		if err != nil {
			helpers.RespondError(w, 500, "internal error", err)
			return
		}

		helpers.RespondeJSON(w, 200, struct {
			Token string `json:"token"`
		}{Token: newToken})

	}

}

func RevokeRefreshToken(cfg *types.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		refreshToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			helpers.RespondError(w, 401, "Unauthorized Access", err)
			return
		}

		err = cfg.DB.RevokeRefreshToken(r.Context(), refreshToken)
		if err != nil {
			helpers.RespondError(w, 500, "internal error", err)
			return
		}
		helpers.RespondeJSON(w, 204, nil)
	}
}

