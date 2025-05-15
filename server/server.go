package server

import (
	"github.com/gin-gonic/gin"
	"listsync/spotify/authz"
	"net/http"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()

	r.GET("/callback", handleCallback)

	r.GET("/authzsuccess", handleAuthzSuccess)
	return r
}

func Start() error {
	r := SetupRoutes()
	return r.Run(":8080")
}

func handleCallback(c *gin.Context) {
	spotify.CallbackHandler(c.Writer, c.Request)
}

func handleAuthzSuccess(c *gin.Context) {
	c.String(http.StatusOK, "Authorization successful")
}
