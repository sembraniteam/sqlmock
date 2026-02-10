package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
)

var openTransactionDB = sql.Open

const (
	debitSQL  = "UPDATE accounts SET balance = balance - ? WHERE id = ?"
	creditSQL = "UPDATE accounts SET balance = balance + ? WHERE id = ?"
)

// TransferBalance moves funds between two accounts inside a single transaction.
func TransferBalance(ctx context.Context, db *sql.DB, fromID, toID, amount int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, debitSQL, amount, fromID); err != nil {
		return fmt.Errorf("debit source account: %w", err)
	}

	if _, err := tx.ExecContext(ctx, creditSQL, amount, toID); err != nil {
		return fmt.Errorf("credit destination account: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// ReadBalanceNoTx demonstrates a non-transactional read operation.
func ReadBalanceNoTx(ctx context.Context, db *sql.DB, accountID int64) (int64, error) {
	var balance int64
	err := db.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE id = ?", accountID).Scan(&balance)
	if err != nil {
		return 0, err
	}

	return balance, nil
}

func main() {
	db, err := openTransactionDB("mysql", "user:pass@tcp(localhost:3306)/app_db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	if err := TransferBalance(context.Background(), db, int64(1), int64(2), int64(100)); err != nil {
		log.Fatal(err)
	}

	log.Println("transfer completed")
}
