package main

import (
	"database/sql"
	"io"
	"os"
	"testing"

	"github.com/sembraniteam/sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func captureBasicStdout(t *testing.T, fn func()) string {
	t.Helper()

	oldStdout := os.Stdout
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = writer

	t.Cleanup(func() {
		os.Stdout = oldStdout
	})

	fn()

	require.NoError(t, writer.Close())
	out, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.NoError(t, reader.Close())

	return string(out)
}

func TestGetUserNameByID(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(m *sqlmock.Mock)
		id          int64
		wantName    string
		wantErr     bool
		errContains string
	}{
		{
			name: "returns_name_when_query_matches_expectation",
			setup: func(m *sqlmock.Mock) {
				m.ExpectQuery("SELECT name FROM users WHERE id = ?").
					WithArgs(int64(1)).
					WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRows("Alice"))
			},
			id:       1,
			wantName: "Alice",
		},
		{
			name: "returns_error_when_no_expectation_exists",
			setup: func(_ *sqlmock.Mock) {
			},
			id:          999,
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
			name, err := GetUserNameByID(db, tt.id)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Empty(t, name)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantName, name)
				require.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}

func TestBasicMain(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(m *sqlmock.Mock)
		wantOutput string
	}{
		{
			name: "prints_name_when_read_query_succeeds",
			setup: func(m *sqlmock.Mock) {
				m.ExpectQuery("SELECT name FROM users WHERE id = ?").
					WithArgs(int64(1)).
					WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRows("Bob"))
			},
			wantOutput: "user name: Bob",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			tt.setup(mock)

			oldOpen := openBasicDB
			t.Cleanup(func() {
				openBasicDB = oldOpen
			})
			openBasicDB = func(driverName, dsn string) (*sql.DB, error) {
				assert.Equal(t, "mysql", driverName)
				assert.Equal(t, "user:pass@tcp(localhost:3306)/app_db", dsn)
				return db, nil
			}

			// Act
			output := captureBasicStdout(t, main)

			// Assert
			assert.Contains(t, output, tt.wantOutput)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
