# Advanced Programming 1 – Assignment 1 (Go Basics)

A multi-package Go CLI application implementing four foundational Go exercises: a Library system, Geometric Shapes with interfaces, a Company employee directory, and a Bank Account manager with transaction history.

## Project Structure

```text
assignment1/
├── go.mod
├── main.go
├── library/
│   ├── library.go
│   └── library_test.go
├── shapes/
│   ├── shapes.go
│   └── shapes_test.go
├── company/
│   ├── company.go
│   └── company_test.go
├── bank/
│   ├── bank.go
│   └── bank_test.go
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Prerequisites & Setup

1. Install **Go 1.22 or later** from [https://go.dev/dl/](https://go.dev/dl/) and verify it is available on your `PATH`:
   ```bash
   go version
   ```
2. Navigate into the project directory:
   ```bash
   cd assignment1
   ```
3. Run the application:
   ```bash
   go run .
   ```
4. Format, vet, test, and inspect commit history:
   ```bash
   gofmt -w .
   go vet ./...
   go test -v ./...
   git log --oneline
   ```

> No third-party dependencies are required—the project uses only the Go standard library.

---

## Sample Sessions

### Main Menu

```text
=== Advanced Programming 1 - Assignment 1 ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
Select an exercise:
```

### Exercise 1 – Library

```text
--- Library Menu ---
1. Add book
2. Borrow book
3. Return book
4. List available books
0. Back
Choose an option: 1
Enter book ID: B1
Enter book title: The Go Programming Language
Enter book author: Alan Donovan
Book "The Go Programming Language" added successfully.

Choose an option: 1
Enter book ID: B1
Enter book title: Duplicate Book
Enter book author: Someone
Error: book with ID "B1" already exists

Choose an option: 2
Enter book ID to borrow: B7
Error: book with ID "B7" not found

Choose an option: 1
Enter book ID: B2
Enter book title: Clean Code
Enter book author: Robert C. Martin
Book "Clean Code" added successfully.

Choose an option: 4
Available Books:
  [B1] The Go Programming Language by Alan Donovan
  [B2] Clean Code by Robert C. Martin

Choose an option: 2
Enter book ID to borrow: B1
Book with ID "B1" borrowed successfully.

Choose an option: 2
Enter book ID to borrow: B1
Error: book "The Go Programming Language" (ID: B1) is already borrowed

Choose an option: 4
Available Books:
  [B2] Clean Code by Robert C. Martin

Choose an option: 3
Enter book ID to return: B1
Book with ID "B1" returned successfully.

Choose an option: 0
```

### Exercise 2 – Shapes

```text
Select an exercise: 2

--- Shapes Summary ---
Rectangle  | Area:    15.00 | Perimeter:    16.00
Circle     | Area:    50.27 | Perimeter:    25.13
Square     | Area:    36.00 | Perimeter:    24.00
Triangle   | Area:     6.00 | Perimeter:    12.00
```

### Exercise 3 – Company

```text
Select an exercise: 3

--- Company Employees ---
[Full-Time] ID: 1 | Name: Amina Nur | Position: Backend Developer | Monthly Salary: $4200.00
[Part-Time] ID: 2 | Name: Daniyar Bek | Position: QA Tester | Rate: $22.50/hr | Hours: 80.0 | Total Pay: $1800.00
[Full-Time] ID: 3 | Name: Timur Alimov | Position: DevOps Engineer | Monthly Salary: $4800.00
[Part-Time] ID: 4 | Name: Sofia Kim | Position: UI/UX Assistant | Rate: $25.00/hr | Hours: 64.5 | Total Pay: $1612.50
```

### Exercise 4 – Bank

```text
Select an exercise: 4

--- Bank Menu (ACC-1001 - Student User) ---
1. Deposit
2. Withdraw
3. Check balance
4. Transaction history
0. Back
Choose an option: 1
Enter deposit amount: 0
Error: deposit amount must be greater than 0

Choose an option: 1
Enter deposit amount: 500
Deposited $500.00. New balance: $500.00

Choose an option: 2
Enter withdrawal amount: 125.50
Withdrew $125.50. New balance: $374.50

Choose an option: 2
Enter withdrawal amount: 1000
Error: insufficient funds: available balance is $374.50, requested $1000.00

Choose an option: 3
Current balance: $374.50

Choose an option: 4
Transaction History:
  1. [2026-12-18 22:35:50] Deposit    $  500.00 | Balance: $  500.00
  2. [2026-12-18 22:35:50] Withdraw   $  125.50 | Balance: $  374.50

Choose an option: 0
```
