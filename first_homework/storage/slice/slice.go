package slices

import bookstruct "first_homework/go/book"

type Slices struct {
	books []bookstruct.Book
}

func NewSlices() *Slices {
	return &Slices{
		books: make([]bookstruct.Book, 0),
	}
}

func (slice *Slices) Add(book bookstruct.Book) int {
	slice.books = append(slice.books, book)
	return book.ID
}

func (slice *Slices) GetByTitle(title string) (bookstruct.Book, bool) {
	for _, book := range slice.books {
		if book.Title == title {
			return book, true
		}
	}

	return bookstruct.Book{}, false
}
