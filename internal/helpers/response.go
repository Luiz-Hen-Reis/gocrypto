package helpers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SendError(c *gin.Context, code int, msg string) {
	c.Header("Content-Type", "application/json")
	c.JSON(code, gin.H{ "error": msg })
}

func SendSuccess(c *gin.Context, data interface{}) {
	c.Header("Content-Type", "application/json")
	c.JSON(http.StatusOK, gin.H{ "data": data })
}
