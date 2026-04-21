package main

import (
	"github.com/gin-gonic/gin"
	"api-gin/routes"
)

func main() {
	router := gin.Default()
	routes.RegisterRoutes(router)
	router.Run("localhost:8080")
}