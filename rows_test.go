package sqlmock

import (
	"database/sql/driver"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRows(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		columns []string
	}{
		{
			name:    "creates_rows_with_multiple_columns",
			columns: []string{"id", "name"},
		},
		{
			name:    "creates_rows_with_empty_columns",
			columns: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			columns := tt.columns

			// Act
			rows := NewRows(columns)

			// Assert
			require.NotNil(t, rows)
			assert.Equal(t, tt.columns, rows.Columns())
		})
	}
}

func TestRowsAddRows(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		columns     []string
		rowsToAdd   [][]any
		expected    [][]driver.Value
		nextResults []error
	}{
		{
			name:      "adds_single_row_with_mixed_values",
			columns:   []string{"id", "name", "active"},
			rowsToAdd: [][]any{{int64(1), "Alice", true}},
			expected: [][]driver.Value{
				{int64(1), "Alice", true},
			},
			nextResults: []error{nil, io.EOF},
		},
		{
			name:      "adds_multiple_rows_in_order",
			columns:   []string{"id", "note"},
			rowsToAdd: [][]any{{int64(10), "first"}, {int64(11), nil}},
			expected: [][]driver.Value{
				{int64(10), "first"},
				{int64(11), nil},
			},
			nextResults: []error{nil, nil, io.EOF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			rows := NewRows(tt.columns)

			// Act
			for _, toAdd := range tt.rowsToAdd {
				returned := rows.AddRows(toAdd...)
				require.Same(t, rows, returned)
			}

			// Assert
			for i, expectedErr := range tt.nextResults {
				dest := make([]driver.Value, len(tt.columns))
				err := rows.Next(dest)
				if expectedErr != nil {
					require.ErrorIs(t, err, expectedErr)
					continue
				}

				require.NoError(t, err, "step %d should not return an error", i)
				assert.Equal(t, tt.expected[i], dest)
			}
		})
	}
}

func TestRowsColumns(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		columns []string
	}{
		{
			name:    "returns_columns_in_same_order",
			columns: []string{"created_at", "id", "status"},
		},
		{
			name:    "returns_empty_columns_when_not_set",
			columns: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			rows := NewRows(tt.columns)

			// Act
			columns := rows.Columns()

			// Assert
			assert.Equal(t, tt.columns, columns)
		})
	}
}

func TestRowsNext(t *testing.T) {
	t.Parallel()

	type nextStep struct {
		expectedErr  error
		expectedDest []driver.Value
	}

	tests := []struct {
		name        string
		columns     []string
		rowsToAdd   [][]any
		initialDest []driver.Value
		steps       []nextStep
	}{
		{
			name:        "returns_eof_when_no_rows",
			columns:     []string{"id"},
			rowsToAdd:   nil,
			initialDest: []driver.Value{"keep"},
			steps: []nextStep{
				{expectedErr: io.EOF, expectedDest: []driver.Value{"keep"}},
			},
		},
		{
			name:        "copies_row_and_then_returns_eof",
			columns:     []string{"id", "score"},
			rowsToAdd:   [][]any{{"u-1", int64(90)}},
			initialDest: []driver.Value{nil, nil},
			steps: []nextStep{
				{expectedErr: nil, expectedDest: []driver.Value{"u-1", int64(90)}},
				{expectedErr: io.EOF, expectedDest: []driver.Value{"u-1", int64(90)}},
			},
		},
		{
			name:        "copies_only_values_that_fit_destination_slice",
			columns:     []string{"id", "score"},
			rowsToAdd:   [][]any{{"u-2", int64(75)}},
			initialDest: []driver.Value{"initial"},
			steps: []nextStep{
				{expectedErr: nil, expectedDest: []driver.Value{"u-2"}},
				{expectedErr: io.EOF, expectedDest: []driver.Value{"u-2"}},
			},
		},
		{
			name:        "iterates_multiple_rows_in_order",
			columns:     []string{"value"},
			rowsToAdd:   [][]any{{"first"}, {"second"}},
			initialDest: []driver.Value{nil},
			steps: []nextStep{
				{expectedErr: nil, expectedDest: []driver.Value{"first"}},
				{expectedErr: nil, expectedDest: []driver.Value{"second"}},
				{expectedErr: io.EOF, expectedDest: []driver.Value{"second"}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			rows := NewRows(tt.columns)
			for _, row := range tt.rowsToAdd {
				rows.AddRows(row...)
			}
			dest := append([]driver.Value(nil), tt.initialDest...)

			// Act + Assert
			for i, step := range tt.steps {
				err := rows.Next(dest)
				if step.expectedErr != nil {
					require.ErrorIs(t, err, step.expectedErr, "step %d", i)
				} else {
					require.NoError(t, err, "step %d", i)
				}

				assert.Equal(t, step.expectedDest, dest, "step %d destination values", i)
			}
		})
	}
}

func TestRowsClose(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{
			name: "returns_nil_error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			rows := NewRows([]string{"id"})
			rows.AddRows(int64(1))

			// Act
			err := rows.Close()

			// Assert
			require.NoError(t, err)
		})
	}
}
