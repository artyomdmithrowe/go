package library

import (
	bookstruct "first_homework/go/book"
	idgenerator "first_homework/go/id"
)

type Storage interface {
	Add(book bookstruct.Book) int
	GetByTitle(title string) (bookstruct.Book, bool)
}

type Library struct {
	storage Storage
	genID   idgenerator.IDGenerator
}

func NewLibrary(storage Storage, generator idgenerator.IDGenerator) *Library {
	return &Library{
		storage: storage,
		genID:   generator,
	}
}

func (library *Library) AddBook(title, author string, year int) int {
	book := bookstruct.NewBook(library.genID.GenerateID(), title, author, year)
	return library.storage.Add(*book)
}

func (library *Library) FindBookByTitle(title string) (bookstruct.Book, bool) {
	return library.storage.GetByTitle(title)
}
