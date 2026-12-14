package library

import (
	"bufio"
	"fmt"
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

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %q already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book with ID %q not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book with ID %q is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book with ID %q not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book with ID %q is not borrowed", id)
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	available := make([]Book, 0)
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}

func readLine(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	return strings.TrimSpace(line), err
}

func RunMenu(lib *Library, reader *bufio.Reader) {
	for {
		fmt.Println("\n--- Library Menu ---")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")

		choice, err := readLine(reader, "Choose an option: ")
		if err != nil {
			fmt.Println("Input error:", err)
			return
		}

		switch choice {
		case "1":
			id, err := readLine(reader, "Enter book ID: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}
			title, err := readLine(reader, "Enter book title: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}
			author, err := readLine(reader, "Enter book author: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}
			if err := lib.AddBook(Book{ID: id, Title: title, Author: author}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			id, err := readLine(reader, "Enter book ID to borrow: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}
			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			id, err := readLine(reader, "Enter book ID to return: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}
			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			} else {
				fmt.Println("Available books:")
				for _, b := range books {
					fmt.Printf("- [%s] %s by %s\n", b.ID, b.Title, b.Author)
				}
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
