package sqlmock

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTxCommit(t *testing.T) {
	commitErr := errors.New("commit failed")

	tests := []struct {
		name         string
		setup        func(c *Conn, m *Mock)
		wantErr      bool
		errSubstr    string
		wantOpsAfter int
		wantTx       bool
	}{
		{
			name: "commits_when_expectation_matches",
			setup: func(c *Conn, m *Mock) {
				c.txStarted = true
				m.ExpectCommit()
			},
			wantErr:      false,
			wantOpsAfter: 0,
			wantTx:       false,
		},
		{
			name: "returns_error_without_active_transaction",
			setup: func(c *Conn, m *Mock) {
				m.ExpectCommit()
			},
			wantErr:      true,
			errSubstr:    "commit without active transaction",
			wantOpsAfter: 1,
			wantTx:       false,
		},
		{
			name: "returns_error_when_no_expectation_remaining",
			setup: func(c *Conn, m *Mock) {
				c.txStarted = true
			},
			wantErr:      true,
			errSubstr:    "no expectation remaining",
			wantOpsAfter: 0,
			wantTx:       true,
		},
		{
			name: "returns_error_when_next_expectation_is_not_commit",
			setup: func(c *Conn, m *Mock) {
				c.txStarted = true
				m.ExpectRollback()
			},
			wantErr:      true,
			errSubstr:    "got COMMIT",
			wantOpsAfter: 1,
			wantTx:       true,
		},
		{
			name: "returns_configured_commit_error",
			setup: func(c *Conn, m *Mock) {
				c.txStarted = true
				m.ExpectCommit().WillReturnError(commitErr)
			},
			wantErr:      true,
			errSubstr:    "commit failed",
			wantOpsAfter: 1,
			wantTx:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()
			conn := &Conn{mock: mock}
			tt.setup(conn, mock)
			tx := &Tx{conn: conn}

			// Act
			err := tx.Commit()

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errSubstr)
				assert.Len(t, mock.ops, tt.wantOpsAfter)
				assert.Equal(t, tt.wantTx, conn.txStarted)
				return
			}

			require.NoError(t, err)
			assert.Len(t, mock.ops, tt.wantOpsAfter)
			assert.Equal(t, tt.wantTx, conn.txStarted)
		})
	}
}

func TestTxRollback(t *testing.T) {
	rollbackErr := errors.New("rollback failed")

	tests := []struct {
		name         string
		setup        func(c *Conn, m *Mock)
		wantErr      bool
		errSubstr    string
		wantOpsAfter int
		wantTx       bool
	}{
		{
			name: "rolls_back_when_expectation_matches",
			setup: func(c *Conn, m *Mock) {
				c.txStarted = true
				m.ExpectRollback()
			},
			wantErr:      false,
			wantOpsAfter: 0,
			wantTx:       false,
		},
		{
			name: "returns_error_without_active_transaction",
			setup: func(c *Conn, m *Mock) {
				m.ExpectRollback()
			},
			wantErr:      true,
			errSubstr:    "rollback without active transaction",
			wantOpsAfter: 1,
			wantTx:       false,
		},
		{
			name: "returns_error_when_no_expectation_remaining",
			setup: func(c *Conn, m *Mock) {
				c.txStarted = true
			},
			wantErr:      true,
			errSubstr:    "no expectation remaining",
			wantOpsAfter: 0,
			wantTx:       true,
		},
		{
			name: "returns_error_when_next_expectation_is_not_rollback",
			setup: func(c *Conn, m *Mock) {
				c.txStarted = true
				m.ExpectCommit()
			},
			wantErr:      true,
			errSubstr:    "got ROLLBACK",
			wantOpsAfter: 1,
			wantTx:       true,
		},
		{
			name: "returns_configured_rollback_error",
			setup: func(c *Conn, m *Mock) {
				c.txStarted = true
				m.ExpectRollback().WillReturnError(rollbackErr)
			},
			wantErr:      true,
			errSubstr:    "rollback failed",
			wantOpsAfter: 1,
			wantTx:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()
			conn := &Conn{mock: mock}
			tt.setup(conn, mock)
			tx := &Tx{conn: conn}

			// Act
			err := tx.Rollback()

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errSubstr)
				assert.Len(t, mock.ops, tt.wantOpsAfter)
				assert.Equal(t, tt.wantTx, conn.txStarted)
				return
			}

			require.NoError(t, err)
			assert.Len(t, mock.ops, tt.wantOpsAfter)
			assert.Equal(t, tt.wantTx, conn.txStarted)
		})
	}
}
