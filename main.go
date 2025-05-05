package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	spotifyauth "github.com/zmb3/spotify/v2/auth"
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

	// Initialize Spotify Authenticator
	spotifyAuth := spotifyauth.New(
		spotifyauth.WithClientID(clientID),
		spotifyauth.WithClientSecret(clientSecret),
		spotifyauth.WithRedirectURL(redirectURI),
		spotifyauth.WithScopes(
			spotifyauth.ScopePlaylistReadPrivate,
			spotifyauth.ScopePlaylistReadCollaborative,
		),
	)

	fmt.Println("Spotify Authenticator successfully created!")
	_ = spotifyAuth // we just create it for now, no usage yet
}
