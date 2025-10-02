package maps

import bookstruct "first_homework/go/book"

type Maps struct {
	books map[int]bookstruct.Book
}

func NewMaps() *Maps {
	return &Maps{
		books: make(map[int]bookstruct.Book, 0),
	}
}

func (map_ *Maps) Add(book bookstruct.Book) int {
	map_.books[book.ID] = book
	return book.ID
}

func (map_ *Maps) GetByTitle(title string) (bookstruct.Book, bool) {
	for _, book := range map_.books {
		if book.Title == title {
			return book, true
		}
	}

	return bookstruct.Book{}, false
}
