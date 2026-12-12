package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"assignment1/bank"
	"assignment1/company"
	"assignment1/library"
	"assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	lib := library.NewLibrary()
	account, err := bank.NewBankAccount("ACC-1001", "Student User", 0)
	if err != nil {
		fmt.Printf("Failed to initialize bank account: %v\n", err)
		return
	}

	for {
		fmt.Println("\n=== Advanced Programming 1 - Assignment 1 ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Select an exercise: ")

		if !scanner.Scan() {
			fmt.Println("\nExiting program.")
			return
		}

		choice := strings.TrimSpace(scanner.Text())
		switch choice {
		case "1":
			library.RunMenu(lib, scanner)
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu(account, scanner)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice. Please enter 1, 2, 3, 4, or 0.")
		}
	}
}
