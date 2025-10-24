package router

import (
	"net/http"

	"github.com/Luiz-Hen-Reis/gocrypto/internal/handlers"
	"github.com/gin-gonic/gin"
)

func initializeRoutes(r *gin.Engine) {
	basePath := "/api/v1"

	v1 := r.Group(basePath)
	{
		v1.GET("/health", func(c *gin.Context)  {
			c.JSON(http.StatusOK, gin.H{
				"status": "healthy",
			})
		})

		v1.GET("/coins", handlers.ListCoinsHandler) // listar moedas via parametro
		v1.GET("/coin/{id}", handlers.ListCoinByIdHandler) // listar uma moeda
		v1.GET("/price", handlers.ListCoinsHandler) // listar cotação baseado em parametros da url
	}
}