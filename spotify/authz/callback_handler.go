package spotify

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func CallbackHandler(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.String(http.StatusBadRequest, "missing authorization code")
		return
	}
	c.Redirect(http.StatusFound, "/authzsuccess")
}
