package repository

import (
	"api-gin/models"
	"errors"
	"strconv"
	"strings"
)

var Books []models.Book
var nextID = 1

func init() {
	CreateBook(models.Book{
		Title: "Singer, The (Quand j'étais chanteur)",
		Author: "Cullin Romaines",
		Quantity: 1,
	})
	CreateBook(models.Book{
		Title: "Kingdom of Heaven",
		Author: "Kathleen Skarin",
		Quantity: 95,
	})
	CreateBook(models.Book{
		Title: "Perfect Holiday, The",
		Author: "Ezri Matuszak",
		Quantity: 39,
	})
}

func FilterBooks(author, title string, minQty int) []models.Book {
	var result []models.Book

	for _, b := range Books {

		// Author filter
		if author != "" && !strings.Contains(strings.ToLower(b.Author), strings.ToLower(author)) {
			continue
		}

		// Title filter
		if title != "" && !strings.Contains(strings.ToLower(b.Title), strings.ToLower(title)) {
			continue
		}

		// Quantity filter
		if minQty > 0 && b.Quantity < minQty {
			continue
		}

		result = append(result, b)
	}

	return result
}

func GetBookByID(id string) (*models.Book, error) {
	for i := range Books {
		if Books[i].ID == id {
			return &Books[i], nil
		}
	}
	return nil, errors.New("book not found")
}

func CreateBook(book models.Book) models.Book {
	book.ID = strconv.Itoa(nextID)
	nextID++
	Books = append(Books, book)
	return book
}

func UpdateBookByID(book models.Book) (*models.Book, error){
	for i := range Books{
		if Books[i].ID == book.ID{
			Books[i].Author = book.Author
			Books[i].Title = book.Title
			Books[i].Quantity = book.Quantity
			return &Books[i], nil
		}
	}

	return nil, errors.New("Book not found")
}

func DeleteBookByID(id string) (*models.Book, error){
	for i := range Books{
		if Books[i].ID == id{
			deletedBook := Books[i]
			Books = append(Books[:i], Books[i+1:]...)
			return &deletedBook, nil
		}
	}

	return nil, errors.New("Book not found")
}