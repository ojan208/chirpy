package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	server := http.Server{
		Addr:    os.Getenv("HOST") + ":" + os.Getenv("PORT"),
		Handler: LoadRoutes(),
	}

	log.Printf("Serving service at %s:%s", os.Getenv("HOST"), os.Getenv("PORT"))
	server.ListenAndServe()
}
