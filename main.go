package main

import (
	"fmt"
	"log"

	"listsync/server"
	"listsync/spotifyclient"
	"listsync/spotifyclient/config"
)

func main() {
	appConfig := config.Load()

	token, loadErr := spotifyclient.LoadTokenFromFile(appConfig.TokenFilePath)
	if loadErr != nil {
		return
	}
	if token.AccessToken == "" {
		fmt.Println("No access token found")
	}

	url := spotifyclient.GenerateAuthURLWith("state-1234")

	fmt.Println("Open this URL in your browser to login to spotify")
	fmt.Println(url)

	serverErr := server.Start()
	if serverErr != nil {
		log.Fatalf("Server failed to start: %v", serverErr)
	}
	fmt.Println("Listening on port http://localhost:8080")
}
