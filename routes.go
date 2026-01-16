package main

import (
	"net/http"

	"github.com/ojan208/chirpy/internal/handlers"
	"github.com/ojan208/chirpy/internal/middlewares"
)

func LoadRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	apiCfg := middlewares.ApiConfig{}

	mux.Handle("/app/", apiCfg.MiddlewareMetricHitInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /api/healthz", handlers.CheckReady)
	mux.HandleFunc("POST /api/validate_chirp", handlers.ValidateChirp)

	mux.HandleFunc("GET /admin/metrics", apiCfg.GetHitCount)
	mux.HandleFunc("POST /admin/reset", apiCfg.ResetHitCount)

	return mux
}
