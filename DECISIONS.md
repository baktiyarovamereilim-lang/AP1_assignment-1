# Design Decisions

Answers to the five prompts from section 4 of Assignment 1, based on the implementation in this repository.

## 1. Library keeps books in a map, and BankAccount keeps transactions in a slice. Why does each collection fit its job? What would get worse if you swapped them?

In `library/library.go`, `Library.Books` is a `map[string]Book` keyed by `Book.ID` because `AddBook`, `BorrowBook`, and `ReturnBook` all need to look up a single book or reject duplicate IDs, which a map handles in average O(1) time. In `bank/bank.go`, `BankAccount.Transactions` is a `[]Transaction` slice because every successful `Deposit` or `Withdraw` is simply appended in chronological order and `GetTransactions` reads the whole history sequentially. If books were stored in a slice, every duplicate check in `AddBook` and every lookup in `BorrowBook` or `ReturnBook` would degrade to an O(n) linear scan. If transactions were stored in a map, we would need to invent artificial keys for each record and lose guaranteed insertion order because Go randomizes map iteration.

## 2. Name one of your methods that must have a pointer receiver. What exactly goes wrong with a value receiver, and how did you check it?

`Deposit(amount float64) error` in `bank/bank.go` must use a pointer receiver (`*BankAccount`) because it modifies `a.Balance` and appends a `Transaction` to `a.Transactions`. With a value receiver (`func (a BankAccount) Deposit`), Go passes a copy of the `BankAccount` struct into the method, so both the updated balance and the appended transaction exist only on that copy and are discarded as soon as `Deposit` returns. I checked this by copying the module to a temporary folder, changing `Deposit` from `(a *BankAccount)` to `(a BankAccount)`, and running `go test -v ./bank`. `TestBankAccountDepositWithdrawAndHistory` immediately failed with `bank_test.go:26: expected balance 500, got 0.00`.

## 3. Company keeps two kinds of employees in one map. How does ListEmployees print the right details for each kind without knowing the concrete type?

In `company/company.go`, both `FullTimeEmployee` and `PartTimeEmployee` implicitly satisfy the `Employee` interface because each defines `GetDetails() string`. That allows `Company.Employees` (`map[uint64]Employee`) to store both structs in the same map without converting them to a single struct type. When `ListEmployees()` iterates through the sorted `uint64` keys and calls `c.Employees[id].GetDetails()`, Go uses dynamic dispatch on the interface value to run the method belonging to the underlying concrete type. As a result, `ListEmployees` prints `MonthlySalary` for full-time staff and `HourlyRate`, `HoursWorked`, and `totalPay` for part-time staff without any type assertion or type switch.

## 4. Change request (describe, do not implement): the library must list available books in the order they were added. What do you change in your types and methods, and why?

To preserve insertion order without giving up fast ID lookups, I would keep `Books map[string]Book` and add an `order []string` field to the `Library` struct in `library/library.go`, initializing it as `make([]string, 0)` inside `NewLibrary()`. Inside `AddBook(b Book) error`, after validating the book and storing `l.Books[b.ID] = b`, I would append `b.ID` to `l.order` so every accepted book is recorded once at the end of the slice. In `ListAvailableBooks() []Book`, I would remove the `sort.Slice` call (which currently sorts by `ID`) and loop `for _, id := range l.order`, appending `l.Books[id]` only when `!book.IsBorrowed`. Keeping the map keeps `AddBook`, `BorrowBook`, and `ReturnBook` at O(1) lookup time, while `order` reliably tracks the exact sequence in which books were added.

## 5. Checkpoint: what did your reviewer find, and what did you change after it (or why did you change nothing)?

<!-- TODO: Fill in after the week 2 checkpoint (or note that it was a self-check), then make your final commit. -->
_Pending checkpoint review._
