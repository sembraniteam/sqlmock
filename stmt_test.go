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
		name         string
		strictTx     bool
		setup        func(c *Conn, m *Mock)
		query        string
		args         []driver.Value
		wantCount    int64
		wantErr      bool
		errSubstr    string
		wantOpsAfter int
	}{
		{
			name: "returns_result_for_matching_expectation",
			setup: func(c *Conn, m *Mock) {
				c.txStarted = true
				m.ExpectExec("UPDATE users SET active = ? WHERE id = ?").
					WithArgs(true, int64(10)).
					WillReturnResult(1)
			},
			query:        "UPDATE users SET active = ? WHERE id = ?",
			args:         []driver.Value{true, int64(10)},
			wantCount:    1,
			wantErr:      false,
			wantOpsAfter: 0,
		},
		{
			name:     "returns_error_without_active_transaction",
			strictTx: true,
			setup: func(c *Conn, m *Mock) {
				m.ExpectExec("DELETE FROM users WHERE id = ?").WithArgs(int64(10))
			},
			query:        "DELETE FROM users WHERE id = ?",
			args:         []driver.Value{int64(10)},
			wantErr:      true,
			errSubstr:    "exec without active transaction",
			wantOpsAfter: 1,
		},
		{
			name: "returns_error_when_no_expectation_remaining",
			setup: func(c *Conn, m *Mock) {
				c.txStarted = true
			},
			query:        "DELETE FROM users WHERE id = ?",
			args:         []driver.Value{int64(10)},
			wantErr:      true,
			errSubstr:    "no expectation remaining",
			wantOpsAfter: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			opts := []Option{}
			if tt.strictTx {
				opts = append(opts, WithStrictTx())
			}
			mock := NewMock(opts...)
			conn := &Conn{mock: mock}
			tt.setup(conn, mock)
			stmt := &Stmt{
				query: tt.query,
				conn:  conn,
			}

			// Act
			result, err := stmt.Exec(tt.args)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, result)
				assert.Contains(t, err.Error(), tt.errSubstr)
				assert.Len(t, mock.ops, tt.wantOpsAfter)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, result)
			affected, err := result.RowsAffected()
			require.NoError(t, err)
			assert.Equal(t, tt.wantCount, affected)
			assert.Len(t, mock.ops, tt.wantOpsAfter)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestStmtQuery(t *testing.T) {
	tests := []struct {
		name         string
		strictTx     bool
		setup        func(c *Conn, m *Mock)
		query        string
		args         []driver.Value
		wantRow      []driver.Value
		wantErr      bool
		errSubstr    string
		wantOpsAfter int
	}{
		{
			name: "returns_rows_for_matching_expectation",
			setup: func(c *Conn, m *Mock) {
				c.txStarted = true
				m.ExpectQuery("SELECT id, name FROM users WHERE id = ?").
					WithArgs(int64(5)).
					WillReturnRows(NewRows([]string{"id", "name"}).AddRows(int64(5), "bob"))
			},
			query:        "SELECT id, name FROM users WHERE id = ?",
			args:         []driver.Value{int64(5)},
			wantRow:      []driver.Value{int64(5), "bob"},
			wantErr:      false,
			wantOpsAfter: 0,
		},
		{
			name:     "returns_error_without_active_transaction",
			strictTx: true,
			setup: func(c *Conn, m *Mock) {
				m.ExpectQuery("SELECT id FROM users WHERE id = ?").WithArgs(int64(404))
			},
			query:        "SELECT id FROM users WHERE id = ?",
			args:         []driver.Value{int64(404)},
			wantErr:      true,
			errSubstr:    "query without active transaction",
			wantOpsAfter: 1,
		},
		{
			name: "returns_error_when_no_expectation_remaining",
			setup: func(c *Conn, m *Mock) {
				c.txStarted = true
			},
			query:        "SELECT id FROM users WHERE id = ?",
			args:         []driver.Value{int64(404)},
			wantErr:      true,
			errSubstr:    "no expectation remaining",
			wantOpsAfter: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			opts := []Option{}
			if tt.strictTx {
				opts = append(opts, WithStrictTx())
			}
			mock := NewMock(opts...)
			conn := &Conn{mock: mock}
			tt.setup(conn, mock)
			stmt := &Stmt{
				query: tt.query,
				conn:  conn,
			}

			// Act
			rows, err := stmt.Query(tt.args)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, rows)
				assert.Contains(t, err.Error(), tt.errSubstr)
				assert.Len(t, mock.ops, tt.wantOpsAfter)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, rows)

			dest := make([]driver.Value, len(tt.wantRow))
			require.NoError(t, rows.Next(dest))
			assert.Equal(t, tt.wantRow, dest)
			require.ErrorIs(t, rows.Next(dest), io.EOF)
			require.NoError(t, rows.Close())
			assert.Len(t, mock.ops, tt.wantOpsAfter)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
