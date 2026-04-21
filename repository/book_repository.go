package repository

import(
	"errors"
	"api-gin/models"
)

var Books = []models.Book{
	{ID:"1", Title:"Singer, The (Quand j'étais chanteur)", Author:"Cullin Romaines", Quantity:1},
	{ID:"2", Title:"Kingdom of Heaven", Author:"Kathleen Skarin", Quantity:95},
	{ID:"3", Title:"Perfect Holiday, The", Author:"Ezri Matuszak", Quantity:39},
}


func GetAllBooks() []models.Book {
	return Books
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
	Books = append(Books, book)
	return book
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