package server

import (
	"github.com/gin-gonic/gin"
	"listsync/spotify"
	"net/http"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()

	r.GET("/callback", func(c *gin.Context) {
		spotify.CallbackHandler(c.Writer, c.Request)
	})

	r.GET("/authzsuccess", func(c *gin.Context) {
		c.String(http.StatusOK, "Authorization successful")
	})
	return r
}

func Start() error {
	r := SetupRoutes()
	return r.Run(":8080")
}
