package main

type Library struct {
	storage Storage
	genID   IDGenerator
}

func NewLibrary(storage Storage, generator IDGenerator) *Library {
	return &Library{
		storage: storage,
		genID:   generator,
	}
}

func (library *Library) AddBook(title, author string, year int) int {
	book := NewBook(library.genID.GenerateID(), title, author, year)
	return library.storage.Add(*book)
}

func (library *Library) FindBookByTitle(title string) (Book, bool) {
	return library.storage.GetByTitle(title)
}
