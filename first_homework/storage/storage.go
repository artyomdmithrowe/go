package storage

import bookstruct "first_homework/go/book"

type Storage interface {
	Add(book bookstruct.Book) int
	GetByTitle(title string) (bookstruct.Book, bool)
}
