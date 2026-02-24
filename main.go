package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"expense_tracker/funcs"
)

// Entry point of the expense tracker CLI.
// It reads user commands and dispatches them to the appropriate handlers.
func main() {
	// Scanner used to read user input from standard input.
	scanner := bufio.NewScanner(os.Stdin)

	// Create a new expense repository.
	repo := funcs.NewRepo()

	fmt.Println("Welcome to expense tracker CLI")

	// Main command loop.
	for {
		fmt.Print("\nCommands: add | list | totals | exit\n>")

		// Read the next line from the user.
		if !scanner.Scan() {
			break
		}

		// Trim spaces from the entered command.
		input := strings.TrimSpace(scanner.Text())

		// Execute the selected command.
		switch input {
		case "add":
			addExpense(scanner, repo)
		case "list":
			listExpense(repo)
		case "totals":
			getTotals(repo)
		case "exit":
			fmt.Println("Exiting....")
			return
		default:
			fmt.Println("unkown command")
		}
	}
}

// addExpense asks the user for expense details and stores a new expense.
func addExpense(scanner *bufio.Scanner, repo *funcs.ExpenseRepo) {
	fmt.Println("Name: ")
	scanner.Scan()
	name := strings.TrimSpace(scanner.Text())

	fmt.Println("Category: ")
	scanner.Scan()
	category := strings.TrimSpace(scanner.Text())

	fmt.Println("Anount: ")
	scanner.Scan()
	amountstr := strings.TrimSpace(scanner.Text())

	// Convert the entered amount from string to float.
	amount, err := strconv.ParseFloat(amountstr, 64)
	if err != nil {
		fmt.Println("Invalid amount")
		return
	}

	// Add the expense to the repository.
	if err := repo.AddExpense(name, category, amount); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Expense added")
}

// listExpense prints all stored expenses.
func listExpense(repo *funcs.ExpenseRepo) {
	// Retrieve all expenses from the repository.
	list, err := repo.ListExpense()
	if err != nil {
		fmt.Println("error listing expenses")
		return
	}

	// Handle the case where there are no expenses.
	if len(list) == 0 {
		fmt.Println("No expenses yet")
		return
	}

	// Print each expense with an index.
	for i, e := range list {
		fmt.Printf("%d. %s | %s | %.2f\n",
			i+1, e.Name, e.Category, e.Amount)
	}
}

// getTotals prints the total amount spent per category.
func getTotals(repo *funcs.ExpenseRepo) {
	// Get totals grouped by category.
	totals := repo.GetTotals()

	// Handle the case where there are no expenses.
	if len(totals) == 0 {
		fmt.Println("No expenses yet")
		return
	}

	// Print each category and its total.
	for cat, total := range totals {
		fmt.Printf("%s : %.2f\n", cat, total)
	}
}
