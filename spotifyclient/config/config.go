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
}

func Load() Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}
	return Config{
		ClientId:      os.Getenv("SPOTIFY_CLIENT_ID"),
		ClientSecret:  os.Getenv("SPOTIFY_CLIENT_SECRET"),
		RedirectUri:   os.Getenv("SPOTIFY_REDIRECT_URI"),
		TokenFilePath: os.Getenv("SPOTIFY_TOKEN_FILE_PATH"),
	}
}
