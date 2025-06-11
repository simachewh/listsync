package authz

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"

	"listsync/spotifyclient"
)

type CodeExchanger interface {
	Exchange(ctx context.Context, code string) (*oauth2.Token, error)
}

func HandleCallback(c *gin.Context) {
	code := getCodeFromQuery(c)
	if code == "" {
		c.String(http.StatusBadRequest, "missing authorization code")
		return
	}
	spotifyclient.Store.AuthCode = code
	c.Redirect(http.StatusFound, "/authzsuccess")
}

func HandleCallbackWith(auth CodeExchanger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract code
		code := getCodeFromQuery(c)
		if code == "" {
			c.String(http.StatusBadRequest, "missing authorization code")
			return
		}
		// Exchange code
		spotifyclient.Store.AuthCode = code
		token, err := auth.Exchange(c.Request.Context(), code)
		if err != nil {
			c.Redirect(http.StatusFound, "/authzfailed")
			return
		}
		if token == nil {
			c.Redirect(http.StatusFound, "/autzfailed")

			return
		}
		spotifyclient.Store.Token = token
		c.Redirect(http.StatusFound, "/authzsuccess")

	}

}

func getCodeFromQuery(c *gin.Context) string {
	code := c.Query("code")
	return code
}
