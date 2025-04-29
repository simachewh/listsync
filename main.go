package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	// Read environment variables
	clientID := os.Getenv("SPOTIFY_CLIENT_ID")
	clientSecret := os.Getenv("SPOTIFY_SECRET")
	redirectURI := os.Getenv("SPOTIFY_REDIRECT_URI")

	fmt.Println("Loaded Environment Variables:")
	fmt.Println("SPOTIFY_ID:", clientID)
	fmt.Println("SPOTIFY_SECRET:", clientSecret)
	fmt.Println("SPOTIFY_REDIRECT_URI:", redirectURI)
}
