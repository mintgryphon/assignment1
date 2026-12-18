# Assignment 1 – Go Basics

One Go module with four small packages: `library`, `shapes`, `company` and `bank`.
`main.go` shows a top-level menu where you choose which exercise to run.

## Project structure

```
assignment1/
├── go.mod
├── main.go        top-level menu
├── library/       books stored in a map
├── shapes/        Shape interface and four shapes
├── company/       Employee interface and two employee types
├── bank/          bank account with transaction history
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## How to run

Requires Go 1.21 or newer.

```
cd assignment1
go run .
```

Checks:

```
gofmt -l .
go vet ./...
```

Both commands print nothing when the code is clean.

## Main menu

```
=== Main Menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
Choose an option:
```

## Exercise 1 – Library

Choose `1` in the main menu. Books are stored in a map keyed by ID.
Book titles and authors may contain spaces.

```
--- Library Menu ---
1. Add book
2. Borrow book
3. Return book
4. List available books
0. Back
Choose an option: 1
Enter book ID: B1
Enter book title: The Go Programming Language
Enter book author: Donovan
Book added.
Choose an option: 1
Enter book ID: B1
Enter book title: Copy
Enter book author: Someone
Error: book with ID "B1" already exists
Choose an option: 2
Enter book ID to borrow: B7
Error: book with ID "B7" not found
Choose an option: 2
Enter book ID to borrow: B1
Book borrowed.
Choose an option: 4
No available books.
Choose an option: 3
Enter book ID to return: B1
Book returned.
Choose an option: 4
Available books:
- [B1] The Go Programming Language by Donovan
Choose an option: 0
```

## Exercise 2 – Shapes

Choose `2`. It prints a `[]Shape` with one shape of each kind.

```
Shapes
Rectangle | Area: 20.00 | Perimeter: 18.00
Circle | Area: 28.27 | Perimeter: 18.85
Square | Area: 16.00 | Perimeter: 16.00
Triangle | Area: 6.00 | Perimeter: 12.00
```

The triangle uses sides 3, 4, 5 and Heron's formula.

## Exercise 3 – Company

Choose `3`. The demo adds one full-time and one part-time employee,
tries to add a duplicate ID, and lists all employees.
The order of the list can differ between runs because Go maps are unordered.

```
Expected error: employee with ID 1 already exists

Company Employees
Full-Time | ID: 1 | Name: Aliya | Monthly Salary: 450000.00
Part-Time | ID: 2 | Name: Timur | Rate: 3500.00 | Hours: 80.00 | Pay: 280000.00
```

## Exercise 4 – Bank

Choose `4`. The account has one balance and a history of successful operations.
Invalid amounts are refused and are not written to the history.

```
Bank Menu
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
Choose an option: 1
Enter deposit amount: 0
Error: deposit amount must be greater than zero
Choose an option: 1
Enter deposit amount: 100
Deposit successful.
Choose an option: 2
Enter withdraw amount: 500
Error: insufficient funds: balance is 100.00
Choose an option: 2
Enter withdraw amount: 30
Withdraw successful.
Choose an option: 3
Current balance: 70.00
Choose an option: 4
Transaction history:
1. deposit: 100.00
2. withdraw: 30.00
Choose an option: 0
```

## Repository link
https://github.com/mintgryphon/assignment1.git