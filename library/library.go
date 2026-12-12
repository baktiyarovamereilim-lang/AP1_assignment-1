package library

import (
	"bufio"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Book represents a book in the library.
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library stores books indexed by their unique ID.
type Library struct {
	Books map[string]Book
}

// NewLibrary creates and initializes a new Library.
func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

// AddBook adds a new book to the library.
func (l *Library) AddBook(b Book) error {
	if l.Books == nil {
		l.Books = make(map[string]Book)
	}

	b.ID = strings.TrimSpace(b.ID)
	b.Title = strings.TrimSpace(b.Title)
	b.Author = strings.TrimSpace(b.Author)

	if b.ID == "" {
		return errors.New("book ID cannot be empty")
	}
	if b.Title == "" {
		return errors.New("book title cannot be empty")
	}
	if b.Author == "" {
		return errors.New("book author cannot be empty")
	}

	if _, exists := l.Books[b.ID]; exists {
		return fmt.Errorf("book with ID %q already exists", b.ID)
	}

	l.Books[b.ID] = b
	return nil
}

// BorrowBook marks a book as borrowed if it exists and is currently available.
func (l *Library) BorrowBook(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("book ID cannot be empty")
	}

	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book with ID %q not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %q (ID: %s) is already borrowed", book.Title, book.ID)
	}

	book.IsBorrowed = true
	l.Books[id] = book
	return nil
}

// ReturnBook marks a borrowed book as returned.
func (l *Library) ReturnBook(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("book ID cannot be empty")
	}

	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book with ID %q not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %q (ID: %s) is not currently borrowed", book.Title, book.ID)
	}

	book.IsBorrowed = false
	l.Books[id] = book
	return nil
}

// ListAvailableBooks returns all books that are not currently borrowed, sorted by ID.
func (l *Library) ListAvailableBooks() []Book {
	available := make([]Book, 0, len(l.Books))
	for _, book := range l.Books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}

	sort.Slice(available, func(i, j int) bool {
		return available[i].ID < available[j].ID
	})

	return available
}

// RunMenu runs the interactive library management menu.
func RunMenu(lib *Library, scanner *bufio.Scanner) {
	if lib == nil {
		lib = NewLibrary()
	}

	for {
		fmt.Println("\n--- Library Menu ---")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")

		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Enter book ID: ")
			if !scanner.Scan() {
				return
			}
			id := scanner.Text()

			fmt.Print("Enter book title: ")
			if !scanner.Scan() {
				return
			}
			title := scanner.Text()

			fmt.Print("Enter book author: ")
			if !scanner.Scan() {
				return
			}
			author := scanner.Text()

			book := Book{
				ID:     id,
				Title:  title,
				Author: author,
			}
			if err := lib.AddBook(book); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Book %q added successfully.\n", strings.TrimSpace(title))
			}

		case "2":
			fmt.Print("Enter book ID to borrow: ")
			if !scanner.Scan() {
				return
			}
			id := scanner.Text()

			if err := lib.BorrowBook(id); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Book with ID %q borrowed successfully.\n", strings.TrimSpace(id))
			}

		case "3":
			fmt.Print("Enter book ID to return: ")
			if !scanner.Scan() {
				return
			}
			id := scanner.Text()

			if err := lib.ReturnBook(id); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Book with ID %q returned successfully.\n", strings.TrimSpace(id))
			}

		case "4":
			available := lib.ListAvailableBooks()
			if len(available) == 0 {
				fmt.Println("No available books in the library.")
				continue
			}
			fmt.Println("\nAvailable Books:")
			for _, b := range available {
				fmt.Printf("  [%s] %s by %s\n", b.ID, b.Title, b.Author)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option. Please choose 1, 2, 3, 4, or 0.")
		}
	}
}
