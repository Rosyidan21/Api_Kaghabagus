package routes

import (
	"api_kaghabagus/models"
	"api_kaghabagus/utils"

	"github.com/gin-gonic/gin"
)

func ProductRoutes(r *gin.Engine) {
	products := []models.Product{
		{ID: 1, Name: "Parfum A", Price: 150000},
		{ID: 2, Name: "Parfum B", Price: 200000},
	}

	r.GET("/products", func(c *gin.Context) {
		utils.Success(c, products)
	})
}
