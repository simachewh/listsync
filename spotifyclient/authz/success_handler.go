package authz

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func HandleAuthzSuccess(c *gin.Context) {
	c.String(http.StatusOK, "Authorization successful")
}
