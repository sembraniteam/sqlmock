package sqlmock

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnyArg(t *testing.T) {
	tests := []struct {
		name string
		want any
	}{
		{
			name: "returns_anyarg_marker",
			want: anyArg{},
		},
		{
			name: "returns_new_marker_each_call_with_same_type",
			want: anyArg{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			require.NotNil(t, tt.want)

			// Act
			arg := AnyArg()

			// Assert
			assert.IsType(t, tt.want, arg)
		})
	}
}

func TestAnyArgOf(t *testing.T) {
	tests := []struct {
		name      string
		build     func() any
		wantType  reflect.Type
		wantPanic bool
	}{
		{
			name: "returns_typed_matcher_for_string",
			build: func() any {
				return AnyArgOf[string]()
			},
			wantType: reflect.TypeOf(""),
		},
		{
			name: "returns_typed_matcher_for_int",
			build: func() any {
				return AnyArgOf[int]()
			},
			wantType: reflect.TypeOf(0),
		},
		{
			name: "returns_typed_matcher_for_pointer_type",
			build: func() any {
				return AnyArgOf[*int]()
			},
			wantType: reflect.TypeOf((*int)(nil)),
		},
		{
			name: "returns_typed_matcher_for_bool",
			build: func() any {
				return AnyArgOf[bool]()
			},
			wantType: reflect.TypeOf(false),
		},
		{
			name: "panics_for_any_type_parameter",
			build: func() any {
				return AnyArgOf[any]()
			},
			wantPanic: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			require.NotNil(t, tt.build)

			// Act
			if tt.wantPanic {
				// Assert
				assert.PanicsWithValue(
					t,
					"sqlmock: AnyArgOf[any]() is invalid, use AnyArg() instead",
					func() {
						_ = tt.build()
					},
				)
				return
			}

			got := tt.build()

			// Assert
			require.NotNil(t, got)

			marker, ok := got.(anyArgOf)
			require.True(t, ok)
			assert.Equal(t, tt.wantType, marker.typ)
		})
	}
}

func TestMatchArgs(t *testing.T) {
	tests := []struct {
		name      string
		expected  []any
		actual    []any
		want      bool
		wantPanic bool
	}{
		{
			name:     "returns_true_when_expected_empty",
			expected: nil,
			actual:   []any{"ignored"},
			want:     true,
		},
		{
			name:     "returns_true_when_expected_empty_slice",
			expected: []any{},
			actual:   []any{1, 2, 3},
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
			expected: []any{1, "Alice"},
			actual:   []any{1, "Alice"},
			want:     true,
		},
		{
			name:     "returns_true_when_wildcard_used",
			expected: []any{AnyArg(), "Alice"},
			actual:   []any{999, "Alice"},
			want:     true,
		},
		{
			name:     "returns_false_when_non_wildcard_differs",
			expected: []any{AnyArg(), "Alice"},
			actual:   []any{999, "Bob"},
			want:     false,
		},
		{
			name:     "returns_true_when_anyarg_matches_nil",
			expected: []any{AnyArg()},
			actual:   []any{nil},
			want:     true,
		},
		{
			name:     "returns_true_when_anyargof_matches_same_type",
			expected: []any{AnyArgOf[int](), "Alice"},
			actual:   []any{10, "Alice"},
			want:     true,
		},
		{
			name:     "returns_false_when_anyargof_type_differs",
			expected: []any{AnyArgOf[int](), "Alice"},
			actual:   []any{"10", "Alice"},
			want:     false,
		},
		{
			name:     "returns_false_when_anyargof_receives_nil",
			expected: []any{AnyArgOf[int]()},
			actual:   []any{nil},
			want:     false,
		},
		{
			name:      "panics_when_comparing_non_comparable_types",
			expected:  []any{[]int{1, 2, 3}},
			actual:    []any{[]int{1, 2, 3}},
			wantPanic: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			require.NotNil(t, tt.actual)

			// Act
			if tt.wantPanic {
				assert.Panics(t, func() {
					_ = matchArgs(tt.expected, tt.actual)
				})
				return
			}

			got := matchArgs(tt.expected, tt.actual)

			// Assert
			assert.Equal(t, tt.want, got)
		})
	}
}
