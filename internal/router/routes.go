package router

import (
	"net/http"

	"github.com/Luiz-Hen-Reis/gocrypto/internal/handlers"
	"github.com/gin-gonic/gin"
)

func initializeRoutes(r *gin.Engine) {
	handlers.InitializeHandlers()

	basePath := "/api/v1"

	v1 := r.Group(basePath)
	{
		v1.GET("/health", func(c *gin.Context)  {
			c.JSON(http.StatusOK, gin.H{
				"status": "healthy",
			})
		})

		v1.GET("/coins", handlers.ListCoinsHandler)
		v1.GET("/coins/:coinId", handlers.GetCoinByIdHandler)
		v1.GET("/prices", handlers.ListPricesHandler)
	}
}