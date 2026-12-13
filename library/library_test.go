package library

import "testing"

func TestLibraryAddBorrowReturnAndList(t *testing.T) {
	lib := NewLibrary()

	if len(lib.ListAvailableBooks()) != 0 {
		t.Fatalf("expected empty available list, got %d", len(lib.ListAvailableBooks()))
	}

	b1 := Book{ID: "B02", Title: "The Go Programming Language", Author: "Alan Donovan"}
	b2 := Book{ID: "B01", Title: "Clean Code", Author: "Robert C. Martin"}

	if err := lib.AddBook(b1); err != nil {
		t.Fatalf("AddBook failed for b1: %v", err)
	}
	if err := lib.AddBook(b2); err != nil {
		t.Fatalf("AddBook failed for b2: %v", err)
	}

	// Duplicate ID should fail
	if err := lib.AddBook(Book{ID: "B01", Title: "Duplicate", Author: "Someone"}); err == nil {
		t.Fatal("expected error for duplicate book ID, got nil")
	}

	// List should be sorted by ID
	available := lib.ListAvailableBooks()
	if len(available) != 2 {
		t.Fatalf("expected 2 available books, got %d", len(available))
	}
	if available[0].ID != "B01" || available[1].ID != "B02" {
		t.Fatalf("expected sorted IDs [B01, B02], got [%s, %s]", available[0].ID, available[1].ID)
	}

	// Borrow B01
	if err := lib.BorrowBook("B01"); err != nil {
		t.Fatalf("BorrowBook failed: %v", err)
	}
	// Borrowing already borrowed book should fail
	if err := lib.BorrowBook("B01"); err == nil {
		t.Fatal("expected error when borrowing already borrowed book, got nil")
	}

	available = lib.ListAvailableBooks()
	if len(available) != 1 || available[0].ID != "B02" {
		t.Fatalf("expected only B02 available, got %+v", available)
	}

	// Return B01
	if err := lib.ReturnBook("B01"); err != nil {
		t.Fatalf("ReturnBook failed: %v", err)
	}
	// Returning already available book should fail
	if err := lib.ReturnBook("B01"); err == nil {
		t.Fatal("expected error when returning non-borrowed book, got nil")
	}

	available = lib.ListAvailableBooks()
	if len(available) != 2 {
		t.Fatalf("expected 2 available books after return, got %d", len(available))
	}
}

func TestLibraryEdgeCases(t *testing.T) {
	lib := NewLibrary()

	invalidBooks := []Book{
		{ID: "", Title: "Title", Author: "Author"},
		{ID: "   ", Title: "Title", Author: "Author"},
		{ID: "B1", Title: "", Author: "Author"},
		{ID: "B1", Title: "Title", Author: ""},
	}
	for _, b := range invalidBooks {
		if err := lib.AddBook(b); err == nil {
			t.Errorf("expected error for invalid book %+v, got nil", b)
		}
	}

	if err := lib.BorrowBook(""); err == nil {
		t.Error("expected error when borrowing empty ID")
	}
	if err := lib.BorrowBook("MISSING"); err == nil {
		t.Error("expected error when borrowing non-existent book")
	}
	if err := lib.ReturnBook(""); err == nil {
		t.Error("expected error when returning empty ID")
	}
	if err := lib.ReturnBook("MISSING"); err == nil {
		t.Error("expected error when returning non-existent book")
	}
}
