package main

import (
	"api_kaghabagus/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// register routes
	routes.ProductRoutes(r)

	r.Run(":8080") // http://localhost:8080
}
