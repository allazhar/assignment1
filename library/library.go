package library

import "fmt"

//L1
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

//L2
type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}

//L3
func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists.", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

//L4
