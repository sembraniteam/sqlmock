package sqlmock

import (
	"context"
	"database/sql/driver"
)

// Conn implements driver.Conn and routes operations to mock expectations.
type Conn struct {
	mock *Mock
}

// Prepare creates a statement bound to this connection for the provided query.
func (c *Conn) Prepare(query string) (driver.Stmt, error) {
	return &Stmt{
		query: query,
		conn:  c,
	}, nil
}

// extractArgs converts driver.NamedValue arguments into a plain value slice.
func extractArgs(args []driver.NamedValue) []any {
	out := make([]any, len(args))
	for i, a := range args {
		out[i] = a.Value
	}
	return out
}

// QueryContext matches a query expectation and returns the configured rows.
func (c *Conn) QueryContext(
	ctx context.Context,
	query string,
	args []driver.NamedValue,
) (driver.Rows, error) {
	exp, err := c.mock.matchQuery(query, extractArgs(args))
	if err != nil {
		return nil, err
	}
	return exp.rows, nil
}

// ExecContext matches an exec expectation and returns the configured result.
func (c *Conn) ExecContext(
	ctx context.Context,
	query string,
	args []driver.NamedValue,
) (driver.Result, error) {
	exp, err := c.mock.matchExec(query, extractArgs(args))
	if err != nil {
		return nil, err
	}
	return exp.result, nil
}

// Close closes the mock connection.
func (c *Conn) Close() error { return nil }

// Begin starts a transaction placeholder for compatibility with database/sql.
func (c *Conn) Begin() (driver.Tx, error) {
	return nil, nil
}
