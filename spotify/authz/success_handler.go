package spotify

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func HandleAuthzSuccess(c *gin.Context) {
	c.String(http.StatusOK, "Authorization successful")
}
