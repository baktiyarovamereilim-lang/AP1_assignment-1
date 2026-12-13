# Design Decisions

This document answers five key design questions for Assignment 1 based on the actual implementation in this repository.

## 1. When and why were pointer receivers used instead of value receivers?

- **Pointer receivers** are used on `*library.Library` (`AddBook`, `BorrowBook`, `ReturnBook`, `ListAvailableBooks`), `*company.Company` (`AddEmployee`, `ListEmployees`), and `*bank.BankAccount` (`Deposit`, `Withdraw`, `GetBalance`, `GetTransactions`).
  - `BankAccount.Deposit` and `BankAccount.Withdraw` mutate `Balance` and append to the `Transactions` slice. With a value receiver, those updates would apply only to a copy and would be lost immediately.
  - `Library` and `Company` manage collections (`Books` and `Employees` maps) and may lazily initialize a `nil` map defensively if a caller constructs the struct directly without calling `NewLibrary()` or `NewCompany()`. Using pointer receivers consistently across all methods on these types also follows standard Go style.
- **Value receivers** are used on `shapes.Rectangle`, `shapes.Circle`, `shapes.Square`, `shapes.Triangle`, `company.FullTimeEmployee`, `company.PartTimeEmployee`, and `bank.Transaction`.
  - These types are small data structs whose methods only read fields to compute values (`Area`, `Perimeter`, `IsValid`) or format strings (`GetDetails`, `String`). Value receivers avoid unintended mutation and allow both values and pointers to satisfy the `Shape` and `Employee` interfaces.

## 2. How are maps handled in `library` and `company`, and why is output sorted?

- In `library/library.go`, `Library.Books` is a `map[string]Book` storing `Book` struct values rather than pointers. Because Go map values are not addressable, modifying a field directly (such as `l.Books[id].IsBorrowed = true`) is not allowed by the compiler. Instead, `BorrowBook` and `ReturnBook` look up a copy (`book, exists := l.Books[id]`), update `book.IsBorrowed`, and write the updated struct back into the map (`l.Books[id] = book`).
- Because Go intentionally randomizes map iteration order, `Library.ListAvailableBooks()` sorts available books by `ID` and `Company.ListEmployees()` sorts employee `uint64` IDs before printing. This makes both CLI output and unit test assertions deterministic.

## 3. How do interfaces (`Shape` and `Employee`) enable polymorphism?

- Go interfaces are satisfied implicitly—no `implements` keyword is needed.
- In `shapes/shapes.go`, `Rectangle`, `Circle`, `Square`, and `Triangle` all implement `Area() float64` and `Perimeter() float64`, so they can all be stored together in a single `[]Shape` slice and processed uniformly in `PrintShapes`. A type switch in `ShapeType` identifies the concrete shape name for formatted output.
- In `company/company.go`, `FullTimeEmployee` and `PartTimeEmployee` both implement `GetDetails() string`, allowing `Company.Employees` (`map[uint64]Employee`) to store different employee types in one collection and print each employee's specific compensation details through the same interface call.

## 4. How are input validation and error handling implemented?

- Every mutating or fallible operation returns a Go `error` with a descriptive message rather than silently failing or panicking:
  - `library`: rejects empty IDs/titles/authors, duplicate book IDs, borrowing missing or already-borrowed books, and returning missing or non-borrowed books.
  - `company`: rejects ID `0`, `nil` employees, and duplicate employee IDs.
  - `bank`: validates amounts in both `parseAmount` (CLI input parsing) and `Deposit`/`Withdraw` (rejecting `<= 0`, `NaN`, `Inf`, and withdrawals exceeding `Balance`). Because errors return early before mutating `Balance` or appending to `Transactions`, only successful operations are saved in transaction history.
  - `shapes`: `Triangle.IsValid()` checks positive sides and the triangle inequality before applying Heron's formula (`math.Sqrt(s * (s-a) * (s-b) * (s-c))`), preventing `NaN` results on invalid triangles.

## 5. Why is the project split into `main` plus four lowercase packages with a shared `bufio.Scanner`?

- Keeping `package main` exclusively in `main.go` separates application wiring and menu navigation from domain logic in `library`, `shapes`, `company`, and `bank`. Each package is lowercase, concise, independently testable (`go test ./...`), and uses only the Go standard library.
- `main.go` creates one `bufio.NewScanner(os.Stdin)` and passes it into `library.RunMenu` and `bank.RunMenu`, along with persistent `lib` and `account` instances. Sharing one scanner prevents lost buffered input across submenus (both interactively and when piping test input), and keeping `lib` and `account` in `main` preserves the user's books and bank balance when navigating back and forth in the menu.
