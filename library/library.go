package library

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

// NewLibrary creates a library with an empty book map.
func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return errors.New("book with ID " + b.ID + " already exists")
	}

	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]

	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}

	book.IsBorrowed = true
	l.books[id] = book

	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]

	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}

	book.IsBorrowed = false
	l.books[id] = book

	return nil
}

// ListAvailableBooks returns books that are not borrowed.
func (l *Library) ListAvailableBooks() []Book {
	var available []Book

	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}

	sort.Slice(available, func(i, j int) bool {
		return available[i].ID < available[j].ID
	})

	return available
}

// Run starts the library menu.
func Run() {
	lib := NewLibrary()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		choice := readLine(reader)

		switch choice {
		case "1":
			fmt.Print("ID: ")
			id := readLine(reader)

			fmt.Print("Title: ")
			title := readLine(reader)

			fmt.Print("Author: ")
			author := readLine(reader)

			err := lib.AddBook(Book{
				ID:     id,
				Title:  title,
				Author: author,
			})

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			fmt.Print("ID: ")
			id := readLine(reader)

			err := lib.BorrowBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			fmt.Print("ID: ")
			id := readLine(reader)

			err := lib.ReturnBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			}

			for _, book := range books {
				fmt.Printf("%s | %s | %s\n", book.ID, book.Title, book.Author)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func readLine(reader *bufio.Reader) string {
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}
