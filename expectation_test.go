package sqlmock

import (
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockExpectQuery(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{name: "adds_query_expectation_to_queue", sql: "SELECT 1"},
		{name: "supports_query_with_args_placeholder", sql: "SELECT id FROM users WHERE id = ?"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()

			// Act
			exp := mock.ExpectQuery(tt.sql)

			// Assert
			require.NotNil(t, exp)
			assert.Equal(t, tt.sql, exp.sql)
			require.Len(t, mock.ops, 1)
			stored, ok := mock.ops[0].(*ExpectedQuery)
			require.True(t, ok)
			assert.Same(t, exp, stored)
		})
	}
}

func TestExpectedQueryWithArgs(t *testing.T) {
	tests := []struct {
		name string
		args []any
	}{
		{name: "stores_query_arguments", args: []any{int64(1), "alice"}},
		{name: "supports_empty_argument_list", args: []any{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			exp := &ExpectedQuery{}

			// Act
			returned := exp.WithArgs(tt.args...)

			// Assert
			assert.Same(t, exp, returned)
			assert.Equal(t, tt.args, exp.args)
		})
	}
}

func TestExpectedQueryWillReturnRows(t *testing.T) {
	tests := []struct {
		name string
		rows *Rows
	}{
		{name: "stores_rows_response", rows: NewRows([]string{"id"}).AddRows(int64(1))},
		{name: "supports_nil_rows", rows: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			exp := &ExpectedQuery{}

			// Act
			exp.WillReturnRows(tt.rows)

			// Assert
			assert.Same(t, tt.rows, exp.rows)
		})
	}
}

func TestExpectedQueryMatch(t *testing.T) {
	tests := []struct {
		name      string
		expected  *ExpectedQuery
		op        runtimeOp
		wantErr   bool
		errSubstr string
	}{
		{
			name:     "returns_nil_for_matching_query",
			expected: (&ExpectedQuery{sql: "SELECT id FROM users WHERE id = ?"}).WithArgs(int64(1)),
			op: runtimeOp{
				kind: "query",
				sql:  "SELECT id FROM users WHERE id = ?",
				args: []any{int64(1)},
			},
			wantErr: false,
		},
		{
			name:     "supports_anyarg_matcher",
			expected: (&ExpectedQuery{sql: "SELECT id FROM users WHERE id = ?"}).WithArgs(AnyArg()),
			op: runtimeOp{
				kind: "query",
				sql:  "SELECT id FROM users WHERE id = ?",
				args: []any{int64(77)},
			},
			wantErr: false,
		},
		{
			name:     "returns_error_when_kind_mismatch",
			expected: (&ExpectedQuery{sql: "SELECT 1"}).WithArgs(),
			op: runtimeOp{
				kind: "exec",
				sql:  "SELECT 1",
			},
			wantErr:   true,
			errSubstr: "expected QUERY",
		},
		{
			name:     "returns_error_when_sql_mismatch",
			expected: (&ExpectedQuery{sql: "SELECT 1"}).WithArgs(),
			op: runtimeOp{
				kind: "query",
				sql:  "SELECT 2",
			},
			wantErr:   true,
			errSubstr: "query sql mismatch",
		},
		{
			name:     "returns_error_when_args_mismatch",
			expected: (&ExpectedQuery{sql: "SELECT id FROM users WHERE id = ?"}).WithArgs(int64(1)),
			op: runtimeOp{
				kind: "query",
				sql:  "SELECT id FROM users WHERE id = ?",
				args: []any{int64(2)},
			},
			wantErr:   true,
			errSubstr: "query args mismatch",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			require.NotNil(t, tt.expected)

			// Act
			err := tt.expected.match(tt.op)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errSubstr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestMockExpectExec(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{name: "adds_exec_expectation_to_queue", sql: "UPDATE users SET active = ? WHERE id = ?"},
		{name: "supports_delete_statement", sql: "DELETE FROM users WHERE id = ?"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()

			// Act
			exp := mock.ExpectExec(tt.sql)

			// Assert
			require.NotNil(t, exp)
			assert.Equal(t, tt.sql, exp.sql)
			require.Len(t, mock.ops, 1)
			stored, ok := mock.ops[0].(*ExpectedExec)
			require.True(t, ok)
			assert.Same(t, exp, stored)

			affected, err := exp.result.RowsAffected()
			require.NoError(t, err)
			assert.Equal(t, int64(1), affected)
		})
	}
}

func TestExpectedExecWithArgs(t *testing.T) {
	tests := []struct {
		name string
		args []any
	}{
		{name: "stores_exec_arguments", args: []any{true, int64(7)}},
		{name: "supports_empty_argument_list", args: []any{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			exp := &ExpectedExec{}

			// Act
			returned := exp.WithArgs(tt.args...)

			// Assert
			assert.Same(t, exp, returned)
			assert.Equal(t, tt.args, exp.args)
		})
	}
}

func TestExpectedExecWillReturnResult(t *testing.T) {
	tests := []struct {
		name     string
		affected int64
	}{
		{name: "stores_rows_affected_result", affected: 3},
		{name: "supports_zero_rows_affected", affected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			exp := &ExpectedExec{}

			// Act
			exp.WillReturnResult(tt.affected)

			// Assert
			require.NotNil(t, exp.result)
			affected, err := exp.result.RowsAffected()
			require.NoError(t, err)
			assert.Equal(t, tt.affected, affected)
		})
	}
}

func TestExpectedExecWillReturnError(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "stores_non_nil_error", err: errors.New("exec failed")},
		{name: "supports_nil_error", err: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			exp := &ExpectedExec{}

			// Act
			exp.WillReturnError(tt.err)

			// Assert
			assert.Equal(t, tt.err, exp.err)
		})
	}
}

func TestExpectedExecMatch(t *testing.T) {
	execErr := errors.New("exec failed")

	tests := []struct {
		name      string
		expected  *ExpectedExec
		op        runtimeOp
		wantErr   bool
		errSubstr string
		wantIsErr error
	}{
		{
			name:     "returns_nil_for_matching_exec",
			expected: (&ExpectedExec{sql: "UPDATE users SET active = ? WHERE id = ?"}).WithArgs(true, int64(1)),
			op: runtimeOp{
				kind: "exec",
				sql:  "UPDATE users SET active = ? WHERE id = ?",
				args: []any{true, int64(1)},
			},
			wantErr: false,
		},
		{
			name:     "returns_configured_exec_error_after_match",
			expected: (&ExpectedExec{sql: "DELETE FROM users WHERE id = ?", err: execErr}).WithArgs(int64(1)),
			op: runtimeOp{
				kind: "exec",
				sql:  "DELETE FROM users WHERE id = ?",
				args: []any{int64(1)},
			},
			wantErr:   true,
			wantIsErr: execErr,
		},
		{
			name:     "returns_error_when_kind_mismatch",
			expected: (&ExpectedExec{sql: "UPDATE users SET active = ? WHERE id = ?"}).WithArgs(true, int64(1)),
			op: runtimeOp{
				kind: "query",
				sql:  "UPDATE users SET active = ? WHERE id = ?",
			},
			wantErr:   true,
			errSubstr: "expected EXEC",
		},
		{
			name:     "returns_error_when_sql_mismatch",
			expected: (&ExpectedExec{sql: "UPDATE users SET active = ? WHERE id = ?"}).WithArgs(true, int64(1)),
			op: runtimeOp{
				kind: "exec",
				sql:  "DELETE FROM users WHERE id = ?",
			},
			wantErr:   true,
			errSubstr: "exec sql mismatch",
		},
		{
			name:     "returns_error_when_args_mismatch",
			expected: (&ExpectedExec{sql: "UPDATE users SET active = ? WHERE id = ?"}).WithArgs(true, int64(1)),
			op: runtimeOp{
				kind: "exec",
				sql:  "UPDATE users SET active = ? WHERE id = ?",
				args: []any{false, int64(1)},
			},
			wantErr:   true,
			errSubstr: "exec args mismatch",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			require.NotNil(t, tt.expected)

			// Act
			err := tt.expected.match(tt.op)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.wantIsErr != nil {
					assert.ErrorIs(t, err, tt.wantIsErr)
					return
				}
				assert.Contains(t, err.Error(), tt.errSubstr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestExpectedExecWillReturnResultType(t *testing.T) {
	tests := []struct {
		name string
	}{
		{name: "stores_driver_rows_affected_implementation"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			exp := &ExpectedExec{}

			// Act
			exp.WillReturnResult(1)

			// Assert
			_, ok := exp.result.(driver.RowsAffected)
			assert.True(t, ok)
		})
	}
}

func TestMockExpectTransactionOps(t *testing.T) {
	tests := []struct {
		name      string
		register  func(m *Mock)
		assertTop func(t *testing.T, op expectedOp)
	}{
		{
			name: "adds_begin_expectation",
			register: func(m *Mock) {
				m.ExpectBegin()
			},
			assertTop: func(t *testing.T, op expectedOp) {
				_, ok := op.(*ExpectedBegin)
				require.True(t, ok)
			},
		},
		{
			name: "adds_commit_expectation",
			register: func(m *Mock) {
				m.ExpectCommit()
			},
			assertTop: func(t *testing.T, op expectedOp) {
				_, ok := op.(*ExpectedCommit)
				require.True(t, ok)
			},
		},
		{
			name: "adds_rollback_expectation",
			register: func(m *Mock) {
				m.ExpectRollback()
			},
			assertTop: func(t *testing.T, op expectedOp) {
				_, ok := op.(*ExpectedRollback)
				require.True(t, ok)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()

			// Act
			tt.register(mock)

			// Assert
			require.Len(t, mock.ops, 1)
			tt.assertTop(t, mock.ops[0])
		})
	}
}

func TestExpectedBeginMatch(t *testing.T) {
	beginErr := errors.New("begin failed")

	tests := []struct {
		name      string
		expected  *ExpectedBegin
		op        runtimeOp
		wantErr   bool
		errSubstr string
		wantIsErr error
	}{
		{
			name:     "returns_nil_for_matching_begin",
			expected: &ExpectedBegin{},
			op:       runtimeOp{kind: "begin"},
			wantErr:  false,
		},
		{
			name:      "returns_configured_error_for_matching_begin",
			expected:  &ExpectedBegin{err: beginErr},
			op:        runtimeOp{kind: "begin"},
			wantErr:   true,
			wantIsErr: beginErr,
		},
		{
			name:      "returns_error_for_kind_mismatch",
			expected:  &ExpectedBegin{},
			op:        runtimeOp{kind: "commit"},
			wantErr:   true,
			errSubstr: "expected BEGIN",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			err := tt.expected.match(tt.op)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.wantIsErr != nil {
					assert.ErrorIs(t, err, tt.wantIsErr)
					return
				}
				assert.Contains(t, err.Error(), tt.errSubstr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestExpectedCommitMatch(t *testing.T) {
	commitErr := errors.New("commit failed")

	tests := []struct {
		name      string
		expected  *ExpectedCommit
		op        runtimeOp
		wantErr   bool
		errSubstr string
		wantIsErr error
	}{
		{
			name:     "returns_nil_for_matching_commit",
			expected: &ExpectedCommit{},
			op:       runtimeOp{kind: "commit"},
			wantErr:  false,
		},
		{
			name:      "returns_configured_error_for_matching_commit",
			expected:  &ExpectedCommit{err: commitErr},
			op:        runtimeOp{kind: "commit"},
			wantErr:   true,
			wantIsErr: commitErr,
		},
		{
			name:      "returns_error_for_kind_mismatch",
			expected:  &ExpectedCommit{},
			op:        runtimeOp{kind: "rollback"},
			wantErr:   true,
			errSubstr: "expected COMMIT",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			err := tt.expected.match(tt.op)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.wantIsErr != nil {
					assert.ErrorIs(t, err, tt.wantIsErr)
					return
				}
				assert.Contains(t, err.Error(), tt.errSubstr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestExpectedRollbackMatch(t *testing.T) {
	rollbackErr := errors.New("rollback failed")

	tests := []struct {
		name      string
		expected  *ExpectedRollback
		op        runtimeOp
		wantErr   bool
		errSubstr string
		wantIsErr error
	}{
		{
			name:     "returns_nil_for_matching_rollback",
			expected: &ExpectedRollback{},
			op:       runtimeOp{kind: "rollback"},
			wantErr:  false,
		},
		{
			name:      "returns_configured_error_for_matching_rollback",
			expected:  &ExpectedRollback{err: rollbackErr},
			op:        runtimeOp{kind: "rollback"},
			wantErr:   true,
			wantIsErr: rollbackErr,
		},
		{
			name:      "returns_error_for_kind_mismatch",
			expected:  &ExpectedRollback{},
			op:        runtimeOp{kind: "begin"},
			wantErr:   true,
			errSubstr: "expected ROLLBACK",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			err := tt.expected.match(tt.op)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.wantIsErr != nil {
					assert.ErrorIs(t, err, tt.wantIsErr)
					return
				}
				assert.Contains(t, err.Error(), tt.errSubstr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestMockExpectationsWereMet(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(m *Mock)
		wantErr   bool
		errSubstr string
	}{
		{
			name:    "returns_nil_when_no_remaining_expectation",
			setup:   func(m *Mock) {},
			wantErr: false,
		},
		{
			name: "returns_error_when_expectation_remaining",
			setup: func(m *Mock) {
				m.ExpectQuery("SELECT 1")
			},
			wantErr:   true,
			errSubstr: "not all expectations were met",
		},
		{
			name: "returns_remaining_count_in_error",
			setup: func(m *Mock) {
				m.ExpectQuery("SELECT 1")
				m.ExpectExec("UPDATE users SET active = ? WHERE id = ?")
			},
			wantErr:   true,
			errSubstr: "(2 remaining)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()
			tt.setup(mock)

			// Act
			err := mock.ExpectationsWereMet()

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errSubstr)
				return
			}
			require.NoError(t, err)
		})
	}
}
