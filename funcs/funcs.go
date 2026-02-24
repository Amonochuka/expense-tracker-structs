package funcs

import (
	"encoding/json"
	"os"
)

// Expense represents a single expense entry.
type Expense struct {
	Name     string
	Amount   float64
	Category string
}

// ExpenseRepo holds all expenses and the file used for persistence.
type ExpenseRepo struct {
	expenses []Expense
	file     string
}

// NewRepo creates a new repository and loads existing data from file.
func NewRepo() *ExpenseRepo {
	r := &ExpenseRepo{
		file: "expenses.json",
	}
	r.load()
	return r
}

// AddExpense adds a new expense and saves the repository to disk.
func (r *ExpenseRepo) AddExpense(name, category string, amount float64) error {
	r.expenses = append(r.expenses, Expense{
		Name:     name,
		Category: category,
		Amount:   amount,
	})

	return r.save()
}

// ListExpense returns all stored expenses.
func (r *ExpenseRepo) ListExpense() ([]Expense, error) {
	return r.expenses, nil
}

// GetTotals returns the total amount per category.
func (r *ExpenseRepo) GetTotals() map[string]float64 {
	totals := make(map[string]float64)

	for _, e := range r.expenses {
		totals[e.Category] += e.Amount
	}
	return totals
}

// save writes the current expenses to the JSON file.
func (r *ExpenseRepo) save() error {
	data, err := json.MarshalIndent(r.expenses, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.file, data, 0644)
}

// load reads expenses from the JSON file if it exists.
func (r *ExpenseRepo) load() {
	data, err := os.ReadFile(r.file)
	if err != nil {
		return // file does not exist yet
	}

	_ = json.Unmarshal(data, &r.expenses)
}
