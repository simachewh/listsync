package spotifyclient

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"listsync/spotifyclient/config"
)

const (
	SuccessRedirectUrl = "/authzsuccess"
	FailureRedirectUrl = "/authzfailed"
)

func (s *AuthService) HandleCallback() gin.HandlerFunc {
	return func(c *gin.Context) {
		appConfig := config.Load()
		// Extract code
		code := getCodeFromQuery(c)
		if code == "" {
			c.String(http.StatusBadRequest, "missing authorization code")
			return
		}
		// Exchange code
		Store.AuthCode = code

		token, exchangeErr := s.CodeExchanger.Exchange(c.Request.Context(), code)
		if token == nil || exchangeErr != nil {
			fmt.Println(fmt.Errorf("failed to exchange token: %v", exchangeErr))
			c.Redirect(http.StatusFound, FailureRedirectUrl)
			return
		}
		if appConfig.TokenFilePath != "" {
			saved, saveErr := SaveTokenToFile(appConfig.TokenFilePath, token)
			if saveErr != nil || !saved {
				// Auth flow isn't considered failed, since user can still use the app. The user will have to authorize again in the future tho
				fmt.Println(fmt.Errorf("failed to save token: %v", saveErr))
				return
			}
		}
		Store.Token = token
		c.Redirect(http.StatusFound, SuccessRedirectUrl)

	}

}

func getCodeFromQuery(c *gin.Context) string {
	code := c.Query("code")
	return code
}
