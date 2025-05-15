package server

import (
	"github.com/gin-gonic/gin"
	"listsync/spotify/authz"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()

	r.GET("/callback", spotify.HandleCallback)

	r.GET("/authzsuccess", spotify.HandleAuthzSuccess)
	return r
}

func Start() error {
	r := SetupRoutes()
	return r.Run(":8080")
}
