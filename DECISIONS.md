# DECISIONS

## 1. Why does Library use a map and BankAccount use a slice?

In `library/library.go`, I use a map to store books. Each book has an ID, so I can find a book using its ID. In `bank/bank.go`, I use a slice to store transactions. New transactions are added using `append()`. A slice is good for keeping operations in order. If I used a slice for books, finding a book would take more time.

## 2. Which method needs a pointer receiver?

In `bank/bank.go`, I use pointer receivers for `Deposit()` and `Withdraw()`. These methods change the account balance. A pointer receiver changes the original account, not a copy. If I used a normal receiver, the balance changes would not be saved in the original account. I checked this by running the bank program.

## 3. How does Company print different employees?

In `company/company.go`, I have an interface called `Employee`. It has one method called `GetDetails()`. There are two employee types: `FullTimeEmployee` and `PartTimeEmployee`. Both have the `GetDetails()` method. The Company stores them in one map and calls `GetDetails()` to print their information.

## 4. How can Library list books in the order they were added?

The Library currently uses a map to store books. A map does not keep the order of added books. I can add a slice to store book IDs. When I add a new book, I also add its ID to the slice. Then I can use this slice to show books in the correct order.

## 5. Checkpoint

I checked my project by myself. First, I ran `go run .` and checked the main menu. Then I ran `go vet ./...` and it showed no errors. I tested adding the same book twice and borrowing a book that does not exist. I also checked the triangle with sides 3, 4 and 5. In the Bank package, I tested a deposit of 0 and a withdrawal above the balance. The program refused these operations and saved only successful transactions.