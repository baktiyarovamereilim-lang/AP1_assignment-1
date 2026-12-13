# AI Usage Disclosure

This file transparently documents how AI assistance was used while completing Advanced Programming 1 – Assignment 1 (Go Basics).

## Tool Used

- **Assistant**: Google Antigravity AI coding assistant.

## How AI Was Used

1. **Project Structure & Implementation**: Assisted in creating `go.mod`, `main.go`, and the four exercise packages (`library`, `shapes`, `company`, `bank`) using only the Go standard library and student-level idiomatic Go.
2. **Edge-Case Validation & Testing**: Assisted in writing unit tests (`*_test.go`) for all four packages to verify normal behavior and edge cases (empty inputs, duplicate IDs, invalid triangles, non-positive amounts, insufficient funds, and transaction history integrity).
3. **Verification & Formatting**: Ran `gofmt -w .`, `go vet ./...`, `go test -v ./...`, and interactive CLI checks via `go run .` to confirm there are no compilation, static-analysis, or runtime errors.
4. **Documentation & Git Setup**: Assisted in drafting `README.md`, `DECISIONS.md`, and this `AI_USAGE.md`, and organizing clean Git commits for completed milestones.

## Human Review & Ownership

All generated code, test cases, and design explanations were reviewed against the assignment specifications to ensure they accurately reflect the implemented Go packages and can be built and run directly with standard `go` commands.
