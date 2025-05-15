package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"listsync/server"
	"listsync/spotify"
	"log"
)

func main() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	// Read environment variables
	config := spotify.LoadConfigFromEnv()

	fmt.Println("Loaded Environment Variables:")
	fmt.Println("SPOTIFY_ID:", config.ClientID)
	fmt.Println("SPOTIFY_SECRET:", config.ClientSecret)
	fmt.Println("SPOTIFY_REDIRECT_URI:", config.RedirectURI)

	// Initialize Spotify Authenticator
	spofifyAuthenticator := spotify.NewAuthenticator(config)

	//Generate Authorization URL
	state := "listsync-state-1234" // todo : randomize this
	url := spotify.GenerateAuthURL(spofifyAuthenticator, state)

	fmt.Println("Open this URL in your browser to login to spotify")
	fmt.Println(url)
	
	serverErr := server.Start()
	if serverErr != nil {
		log.Fatalf("Server failed to start: %v", serverErr)
	}
	fmt.Println("Listening on port http://localhost:8080")
}
