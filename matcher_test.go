package sqlmock

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnyArg(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "returns_anyarg_marker",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			arg := AnyArg()

			// Assert
			_, ok := arg.(anyArg)
			assert.True(t, ok)
		})
	}
}

func TestMatchArgs(t *testing.T) {
	tests := []struct {
		name     string
		expected []any
		actual   []any
		want     bool
	}{
		{
			name:     "returns_true_when_expected_empty",
			expected: nil,
			actual:   []any{"ignored"},
			want:     true,
		},
		{
			name:     "returns_false_when_lengths_differ",
			expected: []any{1},
			actual:   []any{},
			want:     false,
		},
		{
			name:     "returns_true_when_values_match",
			expected: []any{1, "alice"},
			actual:   []any{1, "alice"},
			want:     true,
		},
		{
			name:     "returns_true_when_wildcard_used",
			expected: []any{AnyArg(), "alice"},
			actual:   []any{999, "alice"},
			want:     true,
		},
		{
			name:     "returns_false_when_non_wildcard_differs",
			expected: []any{AnyArg(), "alice"},
			actual:   []any{999, "bob"},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := matchArgs(tt.expected, tt.actual)

			// Assert
			assert.Equal(t, tt.want, got)
		})
	}
}
