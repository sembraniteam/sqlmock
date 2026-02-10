package sqlmock

import (
	"database/sql/driver"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStmtClose(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "returns_nil_error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			stmt := &Stmt{}

			// Act
			err := stmt.Close()

			// Assert
			require.NoError(t, err)
		})
	}
}

func TestStmtNumInput(t *testing.T) {
	tests := []struct {
		name string
		want int
	}{
		{
			name: "returns_minus_one_for_variable_arguments",
			want: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			stmt := &Stmt{}

			// Act
			got := stmt.NumInput()

			// Assert
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestStmtExec(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(m *Mock)
		query     string
		args      []driver.Value
		wantCount int64
		wantErr   bool
		errSubstr string
	}{
		{
			name: "returns_result_for_matching_expectation",
			setup: func(m *Mock) {
				m.ExpectExec("UPDATE users SET active = ? WHERE id = ?").
					WithArgs(true, int64(10)).
					WillReturnResult(1)
			},
			query:     "UPDATE users SET active = ? WHERE id = ?",
			args:      []driver.Value{true, int64(10)},
			wantCount: 1,
			wantErr:   false,
		},
		{
			name:      "returns_error_for_unexpected_exec",
			setup:     func(m *Mock) {},
			query:     "DELETE FROM users WHERE id = ?",
			args:      []driver.Value{int64(10)},
			wantErr:   true,
			errSubstr: "unexpected exec",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()
			tt.setup(mock)
			stmt := &Stmt{
				query: tt.query,
				conn:  &Conn{mock: mock},
			}

			// Act
			result, err := stmt.Exec(tt.args)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, result)
				assert.Contains(t, err.Error(), tt.errSubstr)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, result)
			affected, err := result.RowsAffected()
			require.NoError(t, err)
			assert.Equal(t, tt.wantCount, affected)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestStmtQuery(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(m *Mock)
		query     string
		args      []driver.Value
		wantRow   []driver.Value
		wantErr   bool
		errSubstr string
	}{
		{
			name: "returns_rows_for_matching_expectation",
			setup: func(m *Mock) {
				m.ExpectQuery("SELECT id, name FROM users WHERE id = ?").
					WithArgs(int64(5)).
					WillReturnRows(NewRows([]string{"id", "name"}).AddRows(int64(5), "bob"))
			},
			query:   "SELECT id, name FROM users WHERE id = ?",
			args:    []driver.Value{int64(5)},
			wantRow: []driver.Value{int64(5), "bob"},
			wantErr: false,
		},
		{
			name:      "returns_error_for_unexpected_query",
			setup:     func(m *Mock) {},
			query:     "SELECT id FROM users WHERE id = ?",
			args:      []driver.Value{int64(404)},
			wantErr:   true,
			errSubstr: "unexpected query",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()
			tt.setup(mock)
			stmt := &Stmt{
				query: tt.query,
				conn:  &Conn{mock: mock},
			}

			// Act
			rows, err := stmt.Query(tt.args)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, rows)
				assert.Contains(t, err.Error(), tt.errSubstr)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, rows)

			dest := make([]driver.Value, len(tt.wantRow))
			require.NoError(t, rows.Next(dest))
			assert.Equal(t, tt.wantRow, dest)
			require.ErrorIs(t, rows.Next(dest), io.EOF)
			require.NoError(t, rows.Close())
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
