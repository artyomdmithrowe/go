package bookstruct

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func NewBook(id int, title, author string, year int) *Book {
	return &Book{
		ID:     id,
		Title:  title,
		Author: author,
		Year:   year,
	}
}
