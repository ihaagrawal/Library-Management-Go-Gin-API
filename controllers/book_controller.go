package controllers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"api-gin/models"
	"api-gin/services"
	"strconv"
	"strings"
)

func GetBooks(c *gin.Context) {
	author := c.Query("author")
	title := c.Query("title")
	minQtyStr := c.Query("min_quantity")

	author = strings.ToLower(author)
	title = strings.ToLower(title)

	minQty := 0
	if minQtyStr != ""{
		val, err := strconv.Atoi(minQtyStr)
		if err != nil{
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "Invalid Quantity"})
			return
		}
		minQty = val
	}

	books := services.FilterBooks(author, title, minQty)

	c.IndentedJSON(http.StatusOK, books)
}

func GetBookById(c *gin.Context) {
	id := c.Param("id")

	book, err := services.GetBookById(id)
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

	if(book.Title == ""){
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "Please provide the book title."})
		return;
	}

	if(book.Author == ""){
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "Please provide the book author."})
		return;
	}


	if(book.Quantity <= 0){
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "Please provide a positive integer for the book quantity."})
		return;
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

func UpdateBook(c *gin.Context){
	id := c.Param("id")

	var updatedData models.Book

	if err := c.BindJSON(&updatedData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if(updatedData.Title == ""){
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "Please provide the book title."})
		return;
	}

	if(updatedData.Author == ""){
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "Please provide the book author."})
		return;
	}


	if(updatedData.Quantity <= 0){
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "Please provide a positive integer for the book quantity."})
		return;
	}

	updatedData.ID = id

	updatedBook, err := services.UpdateBook(updatedData)
	if err != nil{
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, updatedBook)
}

func DeleteBook(c *gin.Context){
	id:= c.Param("id")

	book, err := services.GetBookById(id)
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