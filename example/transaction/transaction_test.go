package main

import (
	"bytes"
	"context"
	"database/sql"
	"log"
	"testing"

	"github.com/sembraniteam/sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTransferBalance(t *testing.T) {
	tests := []struct {
		name              string
		setup             func(m *sqlmock.Mock)
		fromID            int64
		toID              int64
		amount            int64
		wantErr           bool
		errContains       string
		checkExpectations bool
	}{
		{
			name: "returns_nil_when_transfer_succeeds",
			setup: func(m *sqlmock.Mock) {
				m.ExpectBegin()
				m.ExpectExec(debitSQL).WithArgs(int64(100), int64(1)).WillReturnResult(1)
				m.ExpectExec(creditSQL).WithArgs(int64(100), int64(2)).WillReturnResult(1)
				m.ExpectCommit()
			},
			fromID:            1,
			toID:              2,
			amount:            100,
			checkExpectations: true,
		},
		{
			name: "returns_error_when_begin_expectation_is_missing",
			setup: func(_ *sqlmock.Mock) {
			},
			fromID:      1,
			toID:        2,
			amount:      100,
			wantErr:     true,
			errContains: "begin transaction: no expectation remaining",
		},
		{
			name: "returns_error_when_debit_expectation_returns_error",
			setup: func(m *sqlmock.Mock) {
				m.ExpectBegin()
				m.ExpectExec(debitSQL).WithArgs(int64(100), int64(1)).WillReturnError(assert.AnError)
			},
			fromID:      1,
			toID:        2,
			amount:      100,
			wantErr:     true,
			errContains: "debit source account",
		},
		{
			name: "returns_error_when_credit_expectation_returns_error",
			setup: func(m *sqlmock.Mock) {
				m.ExpectBegin()
				m.ExpectExec(debitSQL).WithArgs(int64(100), int64(1)).WillReturnResult(1)
				m.ExpectExec(creditSQL).WithArgs(int64(100), int64(2)).WillReturnError(assert.AnError)
			},
			fromID:      1,
			toID:        2,
			amount:      100,
			wantErr:     true,
			errContains: "credit destination account",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			t.Cleanup(func() {
				require.NoError(t, db.Close())
			})
			tt.setup(mock)

			// Act
			err = TransferBalance(context.Background(), db, tt.fromID, tt.toID, tt.amount)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				require.NoError(t, err)
			}

			if tt.checkExpectations {
				require.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}

func TestReadBalanceNoTx(t *testing.T) {
	tests := []struct {
		name              string
		setup             func(m *sqlmock.Mock)
		accountID         int64
		wantBalance       int64
		wantErr           bool
		errContains       string
		checkExpectations bool
	}{
		{
			name: "returns_balance_when_query_matches_expectation",
			setup: func(m *sqlmock.Mock) {
				m.ExpectQuery("SELECT balance FROM accounts WHERE id = ?").
					WithArgs(int64(7)).
					WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRows(int64(900)))
			},
			accountID:         7,
			wantBalance:       900,
			checkExpectations: true,
		},
		{
			name: "returns_error_when_query_expectation_is_missing",
			setup: func(_ *sqlmock.Mock) {
			},
			accountID:   999,
			wantErr:     true,
			errContains: "no expectation remaining",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			t.Cleanup(func() {
				require.NoError(t, db.Close())
			})
			tt.setup(mock)

			// Act
			balance, err := ReadBalanceNoTx(context.Background(), db, tt.accountID)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Zero(t, balance)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantBalance, balance)
			}

			if tt.checkExpectations {
				require.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}

func TestTransactionMain(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(m *sqlmock.Mock)
		wantOutput string
	}{
		{
			name: "prints_success_log_when_transfer_succeeds",
			setup: func(m *sqlmock.Mock) {
				m.ExpectBegin()
				m.ExpectExec(debitSQL).WithArgs(int64(100), int64(1)).WillReturnResult(1)
				m.ExpectExec(creditSQL).WithArgs(int64(100), int64(2)).WillReturnResult(1)
				m.ExpectCommit()
			},
			wantOutput: "transfer completed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			tt.setup(mock)

			oldOpen := openTransactionDB
			t.Cleanup(func() {
				openTransactionDB = oldOpen
			})
			openTransactionDB = func(driverName, dsn string) (*sql.DB, error) {
				assert.Equal(t, "mysql", driverName)
				assert.Equal(t, "user:pass@tcp(localhost:3306)/app_db", dsn)
				return db, nil
			}

			var logBuffer bytes.Buffer
			oldLogWriter := log.Writer()
			t.Cleanup(func() {
				log.SetOutput(oldLogWriter)
			})
			log.SetOutput(&logBuffer)

			// Act
			main()

			// Assert
			assert.Contains(t, logBuffer.String(), tt.wantOutput)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
