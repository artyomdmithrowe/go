package main

type Storage interface {
	Add(book Book) int
	GetByTitle(title string) (Book, bool)
}

type Slices struct {
	books []Book
}

func NewSlices() *Slices {
	return &Slices{
		books: make([]Book, 0),
	}
}

func (slice *Slices) Add(book Book) int {
	slice.books = append(slice.books, book)
	return book.ID
}

func (slice *Slices) GetByTitle(title string) (Book, bool) {
	for _, book := range slice.books {
		if book.Title == title {
			return book, true
		}
	}

	return Book{}, false
}

type Maps struct {
	books map[int]Book
}

func NewMaps() *Maps {
	return &Maps{
		books: make(map[int]Book, 0),
	}
}

func (map_ *Maps) Add(book Book) int {
	map_.books[book.ID] = book
	return book.ID
}

func (map_ *Maps) GetByTitle(title string) (Book, bool) {
	for _, book := range map_.books {
		if book.Title == title {
			return book, true
		}
	}

	return Book{}, false
}
