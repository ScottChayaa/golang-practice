package main

import (
	"errors"
	"log"
	"os"

	"golang-practice/internal/api"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := api.NewRouter().Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
