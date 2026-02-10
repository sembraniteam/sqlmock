package sqlmock

import (
	"context"
	"database/sql/driver"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnPrepare(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{
			name:  "returns_stmt_with_same_query",
			query: "SELECT id FROM users WHERE id = ?",
		},
		{
			name:  "supports_exec_statement_query",
			query: "UPDATE users SET active = ? WHERE id = ?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			conn := &Conn{mock: NewMock()}

			// Act
			stmtRaw, err := conn.Prepare(tt.query)

			// Assert
			require.NoError(t, err)
			require.NotNil(t, stmtRaw)

			stmt, ok := stmtRaw.(*Stmt)
			require.True(t, ok)
			assert.Equal(t, tt.query, stmt.query)
			assert.Same(t, conn, stmt.conn)
		})
	}
}

func TestExtractArgs(t *testing.T) {
	tests := []struct {
		name string
		args []driver.NamedValue
		want []any
	}{
		{
			name: "returns_empty_slice_for_no_args",
			args: []driver.NamedValue{},
			want: []any{},
		},
		{
			name: "extracts_value_field_only",
			args: []driver.NamedValue{
				{Ordinal: 1, Value: int64(10)},
				{Name: "name", Ordinal: 2, Value: "alice"},
			},
			want: []any{int64(10), "alice"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := extractArgs(tt.args)

			// Assert
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestConnQueryContext(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(m *Mock)
		query     string
		args      []driver.NamedValue
		wantRow   []driver.Value
		wantErr   bool
		errSubstr string
	}{
		{
			name: "returns_rows_for_matching_expectation",
			setup: func(m *Mock) {
				m.ExpectQuery("SELECT id, name FROM users WHERE id = ?").
					WithArgs(int64(1)).
					WillReturnRows(NewRows([]string{"id", "name"}).AddRows(int64(1), "alice"))
			},
			query:   "SELECT id, name FROM users WHERE id = ?",
			args:    []driver.NamedValue{{Ordinal: 1, Value: int64(1)}},
			wantRow: []driver.Value{int64(1), "alice"},
			wantErr: false,
		},
		{
			name:      "returns_error_for_unexpected_query",
			setup:     func(m *Mock) {},
			query:     "SELECT id FROM users WHERE id = ?",
			args:      []driver.NamedValue{{Ordinal: 1, Value: int64(99)}},
			wantErr:   true,
			errSubstr: "unexpected query",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()
			tt.setup(mock)
			conn := &Conn{mock: mock}

			// Act
			rows, err := conn.QueryContext(context.Background(), tt.query, tt.args)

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

func TestConnExecContext(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(m *Mock)
		query     string
		args      []driver.NamedValue
		wantCount int64
		wantErr   bool
		errSubstr string
	}{
		{
			name: "returns_result_for_matching_expectation",
			setup: func(m *Mock) {
				m.ExpectExec("UPDATE users SET active = ? WHERE id = ?").
					WithArgs(true, int64(1)).
					WillReturnResult(1)
			},
			query:     "UPDATE users SET active = ? WHERE id = ?",
			args:      []driver.NamedValue{{Ordinal: 1, Value: true}, {Ordinal: 2, Value: int64(1)}},
			wantCount: 1,
			wantErr:   false,
		},
		{
			name:      "returns_error_for_unexpected_exec",
			setup:     func(m *Mock) {},
			query:     "DELETE FROM users WHERE id = ?",
			args:      []driver.NamedValue{{Ordinal: 1, Value: int64(3)}},
			wantErr:   true,
			errSubstr: "unexpected exec",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()
			tt.setup(mock)
			conn := &Conn{mock: mock}

			// Act
			result, err := conn.ExecContext(context.Background(), tt.query, tt.args)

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

func TestConnClose(t *testing.T) {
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
			conn := &Conn{mock: NewMock()}

			// Act
			err := conn.Close()

			// Assert
			require.NoError(t, err)
		})
	}
}

func TestConnBegin(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "returns_nil_tx_and_nil_error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			conn := &Conn{mock: NewMock()}

			// Act
			tx, err := conn.Begin()

			// Assert
			require.NoError(t, err)
			assert.Nil(t, tx)
		})
	}
}
