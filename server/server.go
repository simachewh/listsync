package server

import (
	"github.com/gin-gonic/gin"
	"listsync/spotify"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()

	r.GET("/callback", func(c *gin.Context) {
		spotify.CallbackHandler(c.Writer, c.Request)
	})
	return r
}

func Start() error {
	r := SetupRoutes()
	return r.Run(":8080")
}
