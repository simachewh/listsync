package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ClientId      string
	ClientSecret  string
	RedirectUri   string
	TokenFilePath string
	Port          string
}

func Load() Config {
	err := godotenv.Load("../../.env")
	env := os.Getenv("ENVIRONMENT")
	if env == "prod" {
		if err != nil {
			if !os.IsNotExist(err) {
				log.Println("Error loading .env file")
			} else {
				log.Println("No .env file found")
			}
		}
	}
	return Config{
		ClientId:      os.Getenv("SPOTIFY_CLIENT_ID"),
		ClientSecret:  os.Getenv("SPOTIFY_CLIENT_SECRET"),
		RedirectUri:   os.Getenv("SPOTIFY_REDIRECT_URI"),
		TokenFilePath: os.Getenv("SPOTIFY_TOKEN_FILE_PATH"),
	}
}
