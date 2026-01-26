package types

import (
	"fmt"
	"net/http"

	"sync/atomic"

	"github.com/ojan208/chirpy/internal/database"
	"github.com/ojan208/chirpy/internal/helpers"
)

type ApiConfig struct {
	DB             *database.Queries
	ServerHitCount atomic.Int32
	Platform       string
	Secret         string
}

func (cfg *ApiConfig) MiddlewareMetricHitInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.ServerHitCount.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *ApiConfig) GetHitCount(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/html; charset=utf-8")
	htmlString := fmt.Sprintf(`
<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, cfg.ServerHitCount.Load())
	w.Write([]byte(htmlString))
}

func (cfg *ApiConfig) ResetHitCount(w http.ResponseWriter, r *http.Request) {
	if cfg.Platform != "dev" {
		helpers.RespondError(w, 403, "forbidden method", nil)
		return
	}
	cfg.ServerHitCount.Store(0)
	cfg.DB.DeleteAllUser(r.Context())
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("Counter and user table successfully Reset\n"))
}
