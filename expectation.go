package sqlmock

import (
	"database/sql/driver"
	"fmt"
)

// ExpectedQuery describes a query that should be executed and its response.
type ExpectedQuery struct {
	sql       string
	args      []any
	rows      *Rows
	fulfilled bool
}

// ExpectQuery registers a query expectation and returns it for configuration.
func (m *Mock) ExpectQuery(sql string) *ExpectedQuery {
	m.mu.Lock()
	defer m.mu.Unlock()

	e := &ExpectedQuery{sql: sql}
	m.queries = append(m.queries, e)

	return e
}

// WithArgs sets the expected query arguments.
func (e *ExpectedQuery) WithArgs(args ...any) *ExpectedQuery {
	e.args = args
	return e
}

// WillReturnRows sets the rows returned when the query expectation is matched.
func (e *ExpectedQuery) WillReturnRows(r *Rows) {
	e.rows = r
}

// ExpectedExec describes an exec statement that should be executed and its result.
type ExpectedExec struct {
	sql       string
	args      []any
	result    driver.Result
	fulfilled bool
}

// ExpectExec registers an exec expectation and returns it for configuration.
func (m *Mock) ExpectExec(sql string) *ExpectedExec {
	m.mu.Lock()
	defer m.mu.Unlock()

	e := &ExpectedExec{sql: sql}
	m.execs = append(m.execs, e)
	return e
}

// WithArgs sets the expected exec arguments.
func (e *ExpectedExec) WithArgs(args ...any) *ExpectedExec {
	e.args = args
	return e
}

// WillReturnResult configures the rows-affected result for the exec expectation.
func (e *ExpectedExec) WillReturnResult(affected int64) {
	e.result = driver.RowsAffected(affected)
}

// matchQuery finds the next unfulfilled query expectation that matches input.
func (m *Mock) matchQuery(sql string, args []any) (*ExpectedQuery, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, e := range m.queries {
		if e.fulfilled {
			continue
		}
		if e.sql == sql && matchArgs(e.args, args) {
			e.fulfilled = true
			return e, nil
		}
	}

	return nil, fmt.Errorf("unexpected query: %s args=%v", sql, args)
}

// matchExec finds the next unfulfilled exec expectation that matches input.
func (m *Mock) matchExec(sql string, args []any) (*ExpectedExec, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, e := range m.execs {
		if e.fulfilled {
			continue
		}
		if e.sql == sql && matchArgs(e.args, args) {
			e.fulfilled = true
			return e, nil
		}
	}

	return nil, fmt.Errorf("unexpected exec: %s args=%v", sql, args)
}

// ExpectationsWereMet verifies that all registered expectations were fulfilled.
func (m *Mock) ExpectationsWereMet() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, q := range m.queries {
		if !q.fulfilled {
			return fmt.Errorf("unfulfilled query: %s", q.sql)
		}
	}
	for _, e := range m.execs {
		if !e.fulfilled {
			return fmt.Errorf("unfulfilled exec: %s", e.sql)
		}
	}

	return nil
}
