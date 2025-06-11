package server

import (
	"github.com/gin-gonic/gin"

	"listsync/spotifyclient/authz"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()

	r.GET("/callback", authz.HandleCallback)

	r.GET("/authzsuccess", authz.HandleAuthzSuccess)
	return r
}

func Start() error {
	r := SetupRoutes()
	return r.Run(":8080")
}
