package sqlmock

import (
	"database/sql/driver"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockExpectQuery(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{
			name: "adds_query_expectation_to_queue",
			sql:  "SELECT 1",
		},
		{
			name: "supports_complex_query_string",
			sql:  "SELECT id, name FROM users WHERE id = ?",
		},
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
			require.Len(t, mock.queries, 1)
			assert.Same(t, exp, mock.queries[0])
			assert.False(t, exp.fulfilled)
		})
	}
}

func TestExpectedQueryWithArgs(t *testing.T) {
	tests := []struct {
		name string
		args []any
	}{
		{
			name: "stores_query_arguments",
			args: []any{int64(1), "alice"},
		},
		{
			name: "stores_empty_arguments",
			args: []any{},
		},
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
		{
			name: "stores_rows_response",
			rows: NewRows([]string{"id"}).AddRows(int64(1)),
		},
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

func TestMockExpectExec(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{
			name: "adds_exec_expectation_to_queue",
			sql:  "UPDATE users SET active = ? WHERE id = ?",
		},
		{
			name: "supports_delete_query",
			sql:  "DELETE FROM users WHERE id = ?",
		},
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
			require.Len(t, mock.execs, 1)
			assert.Same(t, exp, mock.execs[0])
			assert.False(t, exp.fulfilled)
		})
	}
}

func TestExpectedExecWithArgs(t *testing.T) {
	tests := []struct {
		name string
		args []any
	}{
		{
			name: "stores_exec_arguments",
			args: []any{true, int64(7)},
		},
		{
			name: "stores_empty_exec_arguments",
			args: []any{},
		},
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
		{
			name:     "stores_rows_affected_result",
			affected: 3,
		},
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

func TestMockMatchQuery(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(m *Mock)
		sql           string
		args          []any
		wantErr       bool
		errSubstr     string
		wantMatched   string
		wantFulfilled bool
	}{
		{
			name: "matches_first_unfulfilled_query",
			setup: func(m *Mock) {
				m.ExpectQuery("SELECT id FROM users WHERE id = ?").WithArgs(int64(1))
			},
			sql:           "SELECT id FROM users WHERE id = ?",
			args:          []any{int64(1)},
			wantErr:       false,
			wantMatched:   "SELECT id FROM users WHERE id = ?",
			wantFulfilled: true,
		},
		{
			name: "supports_anyarg_matcher",
			setup: func(m *Mock) {
				m.ExpectQuery("SELECT id FROM users WHERE id = ?").WithArgs(AnyArg())
			},
			sql:           "SELECT id FROM users WHERE id = ?",
			args:          []any{int64(42)},
			wantErr:       false,
			wantMatched:   "SELECT id FROM users WHERE id = ?",
			wantFulfilled: true,
		},
		{
			name: "skips_fulfilled_expectations",
			setup: func(m *Mock) {
				first := m.ExpectQuery("SELECT 1")
				first.fulfilled = true
				m.ExpectQuery("SELECT 2")
			},
			sql:           "SELECT 2",
			args:          nil,
			wantErr:       false,
			wantMatched:   "SELECT 2",
			wantFulfilled: true,
		},
		{
			name: "returns_error_when_not_matched",
			setup: func(m *Mock) {
				m.ExpectQuery("SELECT 1").WithArgs(int64(1))
			},
			sql:       "SELECT 2",
			args:      []any{int64(1)},
			wantErr:   true,
			errSubstr: "unexpected query",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()
			tt.setup(mock)

			// Act
			got, err := mock.matchQuery(tt.sql, tt.args)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, got)
				assert.Contains(t, err.Error(), tt.errSubstr)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tt.wantMatched, got.sql)
			assert.Equal(t, tt.wantFulfilled, got.fulfilled)
		})
	}
}

func TestMockMatchExec(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(m *Mock)
		sql           string
		args          []any
		wantErr       bool
		errSubstr     string
		wantMatched   string
		wantFulfilled bool
	}{
		{
			name: "matches_first_unfulfilled_exec",
			setup: func(m *Mock) {
				m.ExpectExec("UPDATE users SET active = ? WHERE id = ?").WithArgs(true, int64(1))
			},
			sql:           "UPDATE users SET active = ? WHERE id = ?",
			args:          []any{true, int64(1)},
			wantErr:       false,
			wantMatched:   "UPDATE users SET active = ? WHERE id = ?",
			wantFulfilled: true,
		},
		{
			name: "supports_anyarg_in_exec",
			setup: func(m *Mock) {
				m.ExpectExec("DELETE FROM users WHERE id = ?").WithArgs(AnyArg())
			},
			sql:           "DELETE FROM users WHERE id = ?",
			args:          []any{int64(77)},
			wantErr:       false,
			wantMatched:   "DELETE FROM users WHERE id = ?",
			wantFulfilled: true,
		},
		{
			name: "returns_error_when_exec_not_matched",
			setup: func(m *Mock) {
				m.ExpectExec("UPDATE users SET active = ? WHERE id = ?").WithArgs(true, int64(1))
			},
			sql:       "DELETE FROM users WHERE id = ?",
			args:      []any{int64(1)},
			wantErr:   true,
			errSubstr: "unexpected exec",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()
			tt.setup(mock)

			// Act
			got, err := mock.matchExec(tt.sql, tt.args)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, got)
				assert.Contains(t, err.Error(), tt.errSubstr)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tt.wantMatched, got.sql)
			assert.Equal(t, tt.wantFulfilled, got.fulfilled)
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
			name: "returns_nil_when_all_expectations_fulfilled",
			setup: func(m *Mock) {
				m.ExpectQuery("SELECT 1")
				m.ExpectExec("UPDATE users SET active = ? WHERE id = ?").WithArgs(true, int64(1))
				_, _ = m.matchQuery("SELECT 1", nil)
				_, _ = m.matchExec("UPDATE users SET active = ? WHERE id = ?", []any{true, int64(1)})
			},
			wantErr: false,
		},
		{
			name: "returns_error_for_unfulfilled_query",
			setup: func(m *Mock) {
				m.ExpectQuery("SELECT id FROM users")
			},
			wantErr:   true,
			errSubstr: "unfulfilled query",
		},
		{
			name: "returns_error_for_unfulfilled_exec",
			setup: func(m *Mock) {
				m.ExpectExec("DELETE FROM users WHERE id = ?").WithArgs(int64(9))
			},
			wantErr:   true,
			errSubstr: "unfulfilled exec",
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

func TestExpectedExecWillReturnResultType(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "stores_driver_result_implementation",
		},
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
