# Assignment 1 – Go Basics

## Description

This project was created for Advanced Programming 1.

It contains four exercises using Go packages, structs, methods, interfaces, maps, slices and loops.

## Project Structure

```text
assignment1/
├── main.go
├── go.mod
├── library/
│   └── library.go
├── shapes/
│   └── shapes.go
├── company/
│   └── company.go
├── bank/
│   └── bank.go
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## How to Run

Open the project folder in the terminal and run:

```bash
go run .
```

The main menu contains four exercises:

1. Library
2. Shapes
3. Company
4. Bank
0. Exit

## Exercise 1 – Library Management System

The library package manages books using a map.

Features:
- Add a book.
- Borrow a book.
- Return a book.
- List available books.
- Check errors for duplicate IDs and invalid operations.

Sample session:

```text
=== Library ===
1. Add book
2. Borrow
3. Return
4. List available
0. Back

Choose: 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
```

## Exercise 2 – Shapes

The shapes package uses the Shape interface.

It contains:
- Rectangle
- Circle
- Square
- Triangle

Each shape implements Area() and Perimeter().

Sample output:

```text
Rectangle   area: 12.00   perimeter: 14.00
Circle      area: 3.14    perimeter: 6.28
Square      area: 4.00    perimeter: 8.00
Triangle    area: 6.00    perimeter: 12.00
```

## Exercise 3 – Company

The company package manages two types of employees:
- FullTimeEmployee
- PartTimeEmployee

Both implement the Employee interface.

Employees are stored in a map using their ID.

Features:
- Add employees.
- Check duplicate IDs.
- Display employee details.

## Exercise 4 – Bank Account

The bank package simulates a bank account.

Features:
- Deposit money.
- Withdraw money.
- Check balance.
- View transaction history.

The program does not allow zero or negative transactions or withdrawals above the current balance.

## Project Checks

The following commands were executed:

```bash
gofmt -w main.go library/library.go shapes/shapes.go company/company.go bank/bank.go
go test ./...
go vet ./...
go run .
```

All commands completed without errors. Go reported no test files because separate test files have not been created.