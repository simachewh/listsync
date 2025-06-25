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
	if err := godotenv.Load("../../.env"); err != nil {
		if !os.IsNotExist(err) {
			log.Println("Error loading .env file")
		}
	}
	return Config{
		ClientId:      os.Getenv("SPOTIFY_CLIENT_ID"),
		ClientSecret:  os.Getenv("SPOTIFY_CLIENT_SECRET"),
		RedirectUri:   os.Getenv("SPOTIFY_REDIRECT_URI"),
		TokenFilePath: os.Getenv("SPOTIFY_TOKEN_FILE_PATH"),
	}
}
