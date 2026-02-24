# Expense Tracker CLI (Go)

A simple command-line expense tracker written in Go.  
It allows you to add expenses, list them, and view totals per category.  
Expenses are persisted locally using a JSON file.

---

## Features

- Add an expense (name, category, amount)
- List all expenses
- Show totals per category
- JSON-based persistence (data survives restarts)

---

## Project Structure


expense_tracker/

├── go.mod

├── main.go

└── funcs/

└── funcs.go

## How to Run

From the project root:

```bash
go run .
Commands

Inside the application:

add – add a new expense

list – list all expenses

totals – show totals per category

exit – quit the application

Example
> add
Name:
Coffee
Category:
Food
Amount:
3.5
Expense added
> list
1. Coffee | Food | 3.50
> totals
Food : 3.50
Persistence

Expenses are saved to a local file named expenses.json.

The file is created automatically after the first expense is added.

Data is loaded automatically when the application starts.

Notes

This project is a small learning CLI application focused on:

basic Go I/O

structs and methods

a simple repository pattern

JSON file persistence