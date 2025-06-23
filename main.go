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

	token, err := spotifyclient.LoadTokenFromFile(appConfig.TokenFilePath)
	if err != nil || token.AccessToken == "" {
		authUrl := spotifyclient.StartAuthFlow()
		fmt.Println("Open this URL in your browser to login to spotify")
		fmt.Println(authUrl)
	}

	serverErr := server.Start()
	if serverErr != nil {
		log.Fatalf("Server failed to start: %v", serverErr)
	}
	fmt.Println("Listening on port http://localhost:8080")
}
