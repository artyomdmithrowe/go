package main

import "fmt"

func main() {
	RowGenerator := NewRowIDGenerator(0)

	books := []Book{
		{Title: "Отцы и дети", Author: "И.С. Гоголь", Year: 1862},
		{Title: "Моби Дик", Author: "Г. Мелвилл", Year: 1851},
		{Title: "Заметки о женской логике", Author: "Д.В. Беклемишев", Year: 2013},
		{Title: "Гранатовый браслет", Author: "А.И. Куприн", Year: 1911},
		{Title: "Коллекционер", Author: "Д. Фаулз", Year: 1963},
	}

	library_first := NewLibrary(NewSlices(), RowGenerator)
	for _, book := range books {
		id := library_first.AddBook(book.Title, book.Author, book.Year)
		fmt.Printf("Добавлена книга: %s (Author: %s, Year: %d, ID: %d)\n", book.Title, book.Author, book.Year, id)
	}

	book, status := library_first.FindBookByTitle("Гранатовый браслет")
	if status {
		fmt.Printf("Найдена книга: %s (Author: %s, Year: %d, ID: %d)\n", book.Title, book.Author, book.Year, book.ID)
	} else {
		fmt.Printf("Не найдена книга.")
	}

	book, status = library_first.FindBookByTitle("Война и мир")
	if status {
		fmt.Printf("Найдена книга: %s (Author: %s, Year: %d, ID: %d)\n", book.Title, book.Author, book.Year, book.ID)
	} else {
		fmt.Printf("Не найдена книга\n")
	}

	RandomGenerator := NewRandomIDGenerator(int(1e9))

	library_second := NewLibrary(NewMaps(), RandomGenerator)
	for _, book := range books {
		id := library_second.AddBook(book.Title, book.Author, book.Year)
		fmt.Printf("Добавлена книга: %s (Author: %s, Year: %d, ID: %d)\n", book.Title, book.Author, book.Year, id)
	}

	book, status = library_second.FindBookByTitle("Заметки о женской логике")
	if status {
		fmt.Printf("Найдена книга: %s (Author: %s, Year: %d, ID: %d)\n", book.Title, book.Author, book.Year, book.ID)
	} else {
		fmt.Printf("Не найдена книга.")
	}

	book, status = library_second.FindBookByTitle("Война и мир")
	if status {
		fmt.Printf("Найдена книга: %s (Author: %s, Year: %d, ID: %d)\n", book.Title, book.Author, book.Year, book.ID)
	} else {
		fmt.Printf("Не найдена книга\n")
	}
}
