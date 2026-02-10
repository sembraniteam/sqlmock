package sqlmock

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	// Arrange
	db, mock, err := New()
	require.NoError(t, err)
	require.NotNil(t, db)
	require.NotNil(t, mock)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	tests := []struct {
		name string
		run  func(t *testing.T, mock *Mock)
	}{
		{
			name: "creates_working_db_for_expected_query",
			run: func(t *testing.T, mock *Mock) {
				// Arrange
				const query = "SELECT id, name FROM users WHERE id = ?"
				mock.ExpectQuery(query).
					WithArgs(int64(7)).
					WillReturnRows(NewRows([]string{"id", "name"}).AddRows(int64(7), "Alice"))

				// Act
				var id int64
				var name string
				err := db.QueryRow(query, int64(7)).Scan(&id, &name)

				// Assert
				require.NoError(t, err)
				assert.Equal(t, int64(7), id)
				assert.Equal(t, "Alice", name)
				require.NoError(t, mock.ExpectationsWereMet())
			},
		},
		{
			name: "returns_error_for_unexpected_query",
			run: func(t *testing.T, mock *Mock) {
				// Arrange
				const query = "SELECT id FROM users WHERE id = ?"

				// Act
				rows, err := db.Query(query, int64(999))

				// Assert
				require.Error(t, err)
				assert.Nil(t, rows)
				assert.Contains(t, err.Error(), "unexpected query")
				require.NoError(t, mock.ExpectationsWereMet())
			},
		},
		{
			name: "creates_working_db_for_expected_exec",
			run: func(t *testing.T, mock *Mock) {
				// Arrange
				const query = "UPDATE users SET active = ? WHERE id = ?"
				mock.ExpectExec(query).WithArgs(true, int64(7)).WillReturnResult(1)

				// Act
				result, err := db.Exec(query, true, int64(7))

				// Assert
				require.NoError(t, err)
				require.NotNil(t, result)

				affected, err := result.RowsAffected()
				require.NoError(t, err)
				assert.Equal(t, int64(1), affected)
				require.NoError(t, mock.ExpectationsWereMet())
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, mock)
		})
	}

	t.Run("panics_when_called_more_than_once", func(t *testing.T) {
		// Act + Assert
		assert.Panics(t, func() {
			_, _, _ = New()
		})
	})
}
