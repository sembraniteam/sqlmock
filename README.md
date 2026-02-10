# SQL Mock

A lightweight SQL mock driver for Go that helps you test code using `database/sql` without a real database connection.

This package provides:
- Expectation-based query and exec matching.
- Simple argument matching, including wildcard support via `AnyArg()`.
- In-memory rows builder for deterministic query results.
- Final expectation verification with `ExpectationsWereMet()`.

## Install

```bash
go get github.com/sembraniteam/sqlmock
```

## Simple Usage

### Connect to SQL database

```go
package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func GetUserNameByID(db *sql.DB, id int) (string, error) {
	var name string
	err := db.QueryRow("SELECT name FROM users WHERE id = ?", id).Scan(&name)
	if err != nil {
		return "", err
	}
	return name, nil
}

func main() {
	db, err := sql.Open("mysql", "user:pass@tcp(localhost:3306)/app_db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	name, err := GetUserNameByID(db, 1)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("user name:", name)
}
```

### Test code for the application function above

```go
package main

import (
	"testing"

	"github.com/sembraniteam/sqlmock"
	"github.com/stretchr/testify/require"
)

func TestGetUserNameByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	rows := sqlmock.NewRows([]string{"name"}).AddRows("Alice")
	mock.ExpectQuery("SELECT name FROM users WHERE id = ?").
		WithArgs(1).
		WillReturnRows(rows)

	name, err := GetUserNameByID(db, 1)
	require.NoError(t, err)
	require.Equal(t, "Alice", name)
	require.NoError(t, mock.ExpectationsWereMet())
}
```

## Wildcard Argument Matching

Use `AnyArg()` or `AnyArgOf[T]()` when the exact argument value is not important:

```go
mock.ExpectExec("INSERT INTO sessions (id, created_at, updated_at) VALUES (?, ?, ?)").
	WithArgs(
		1, 
		minisqlmock.AnyArg(), 
		minisqlmock.AnyArgOf[time.Time](), 
	).
	WillReturnResult(1)
```
