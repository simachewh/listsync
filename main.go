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

	// Initialize Spotify Authenticator
	spotifyAuthenticator := spotify.NewAuthenticator(config)

	//Generate Authorization URL
	state := "listsync-state-1234" // todo : randomize this
	url := spotify.GenerateAuthURL(spotifyAuthenticator, state)

	fmt.Println("Open this URL in your browser to login to spotify")
	fmt.Println(url)

	serverErr := server.Start()
	if serverErr != nil {
		log.Fatalf("Server failed to start: %v", serverErr)
	}
	fmt.Println("Listening on port http://localhost:8080")
}
