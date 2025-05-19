package spotify

import (
	"github.com/gin-gonic/gin"
	"listsync/spotifyclient"
	"net/http"
)

func HandleCallback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.String(http.StatusBadRequest, "missing authorization code")
		return
	}
	spotifyclient.Store.AuthCode = code
	c.Redirect(http.StatusFound, "/authzsuccess")
}
