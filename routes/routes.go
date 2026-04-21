package routes

import (
	"github.com/gin-gonic/gin"
	"api-gin/controllers"
)

func RegisterRoutes(router *gin.Engine) {
	router.GET("/books", controllers.GetBooks)
	router.GET("/books/:id", controllers.GetBook)

	router.POST("/books", controllers.CreateBook)

	router.PATCH("/books/:id/checkout", controllers.CheckoutBook)
	router.PATCH("/books/:id/checkin", controllers.CheckinBook)
	router.PATCH("/books/:id/update", controllers.UpdateBook)

	router.DELETE("/books/:id/delete", controllers.DeleteBook)
}