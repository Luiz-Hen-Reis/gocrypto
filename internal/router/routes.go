package router

import (
	"net/http"

	docs "github.com/Luiz-Hen-Reis/gocrypto/docs"
	"github.com/Luiz-Hen-Reis/gocrypto/internal/handlers"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func initializeRoutes(r *gin.Engine) {
	handlers.InitializeHandlers()

	basePath := "/api/v1"
	
	docs.SwaggerInfo.BasePath = basePath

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

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}