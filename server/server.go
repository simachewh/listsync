package server

import (
	"github.com/gin-gonic/gin"

	"listsync/spotifyclient"
	"listsync/spotifyclient/authz"
	"listsync/spotifyclient/config"
)

var appConfig config.Config

func SetupRoutes() *gin.Engine {
	router := gin.Default()
	exchanger := authz.NewSpotifyTokenExchanger()
	authService := spotifyclient.NewAuthService(spotifyclient.Store, exchanger)

	router.GET("/callback", authService.HandleCallback())

	router.GET("/authzsuccess", authz.HandleAuthzSuccess)
	return router
}

func Start() error {
	r := SetupRoutes()
	port := appConfig.Port
	if port == "" {
		port = "8080"
	}
	return r.Run(":" + port)
}
