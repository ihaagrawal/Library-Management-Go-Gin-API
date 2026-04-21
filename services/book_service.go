package services

import (
	"errors"
	"api-gin/models"
	"api-gin/repository"
)

func GetBooks() []models.Book {
	return repository.GetAllBooks()
}

func GetBook(id string) (*models.Book, error) {
	return repository.GetBookByID(id)
}

func CreateBook(book models.Book) models.Book {
	return repository.CreateBook(book)
}

func CheckoutBook(id string) (*models.Book, error) {
	book, err := repository.GetBookByID(id)
	if err != nil {
		return nil, err
	}

	if book.Quantity <= 0 {
		return nil, errors.New("book not available")
	}

	book.Quantity--
	return book, nil
}

func CheckinBook(id string) (*models.Book, error) {
	book, err := repository.GetBookByID(id)
	if err != nil {
		return nil, err
	}

	book.Quantity++
	return book, nil
}

func DeleteBook(id string) (*models.Book, error){
	deletedBook, err := repository.DeleteBookByID(id)
	if err != nil {
		return nil, err
	}

	return deletedBook, nil
}

func UpdateBook(book models.Book) (*models.Book, error){
	updatedBook, err := repository.UpdateBookByID(book)
	if err != nil {
		return nil, err
	}

	return updatedBook, nil
}