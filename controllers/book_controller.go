package controllers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"api-gin/models"
	"api-gin/services"
)

func GetBooks(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, services.GetBooks())
}

func GetBook(c *gin.Context) {
	id := c.Param("id")

	book, err := services.GetBook(id)
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	c.IndentedJSON(http.StatusOK, book)
}

func CreateBook(c *gin.Context) {
	var book models.Book

	if err := c.BindJSON(&book); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusCreated, services.CreateBook(book))
}

func CheckoutBook(c *gin.Context) {
	id := c.Param("id")

	book, err := services.CheckoutBook(id)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, book)
}

func CheckinBook(c *gin.Context) {
	id := c.Param("id")

	book, err := services.CheckinBook(id)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, book)
}

func DeleteBook(c *gin.Context){
	id:= c.Param("id")

	book, err := services.GetBook(id)
	if err != nil{
		c.IndentedJSON(http.StatusNotFound, gin.H{"err": err.Error()})
		return
	}

	deletedBook, err := services.DeleteBook(book.ID)
	if err != nil{
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, deletedBook)
}

func UpdateBook(c *gin.Context){
	id := c.Param("id")

	var updatedData models.Book

	if err := c.BindJSON(&updatedData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedData.ID = id

	updatedBook, err := services.UpdateBook(updatedData)
	if err != nil{
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, updatedBook)
}