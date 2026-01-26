package main

import (
	"log"
	"net/http"
	"os"

	"database/sql"

	_ "github.com/lib/pq"
	"github.com/ojan208/chirpy/internal/database"
	"github.com/ojan208/chirpy/internal/handlers"
	"github.com/ojan208/chirpy/internal/types"
)

func LoadRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	apiCfg := types.ApiConfig{}
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	apiCfg.DB = database.New(db)
	apiCfg.Platform = os.Getenv("PLATFORM")
	apiCfg.Secret = os.Getenv("JWT_SECRET")

	mux.Handle("/app/", apiCfg.MiddlewareMetricHitInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /api/healthz", handlers.CheckReady)

	mux.HandleFunc("GET /admin/metrics", apiCfg.GetHitCount)
	mux.HandleFunc("POST /admin/reset", apiCfg.ResetHitCount)

	mux.HandleFunc("POST /api/refresh", handlers.RefreshAccessToken(&apiCfg))
	mux.HandleFunc("POST /api/revoke", handlers.RevokeRefreshToken(&apiCfg))

	mux.HandleFunc("POST /api/users", handlers.CreateUser(&apiCfg))
	mux.HandleFunc("POST /api/login", handlers.Login(&apiCfg))

	mux.HandleFunc("POST /api/chirps", handlers.CreateChirps(&apiCfg))
	mux.HandleFunc("GET /api/chirps", handlers.GetChrips(&apiCfg))
	mux.HandleFunc("GET /api/chirps/{chirpID}", handlers.GetChirpById(&apiCfg))

	return mux
}
