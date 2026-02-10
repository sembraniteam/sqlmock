package sqlmock

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMock(t *testing.T) {
	tests := []struct {
		name      string
		createTwo bool
		opts      []Option
		wantTx    bool
	}{
		{
			name:      "initializes_empty_operation_queue_with_default_non_strict_tx",
			createTwo: false,
			opts:      nil,
			wantTx:    false,
		},
		{
			name:      "applies_with_strict_tx_option",
			createTwo: false,
			opts:      []Option{WithStrictTx()},
			wantTx:    true,
		},
		{
			name:      "returns_distinct_instances_per_call",
			createTwo: true,
			opts:      nil,
			wantTx:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			first := NewMock(tt.opts...)

			// Assert
			require.NotNil(t, first)
			assert.Empty(t, first.ops)
			assert.Equal(t, tt.wantTx, first.strictTx)

			// Ensure mutex is initialized and usable.
			first.mu.Lock()
			first.mu.Unlock()

			if tt.createTwo {
				second := NewMock()
				require.NotNil(t, second)
				assert.NotSame(t, first, second)
				assert.Empty(t, second.ops)
				assert.False(t, second.strictTx)
			}
		})
	}
}

func TestMockNext(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(m *Mock)
		wantErr   bool
		errSubstr string
		wantType  any
	}{
		{
			name:      "returns_error_when_no_expectation_remaining",
			setup:     func(m *Mock) {},
			wantErr:   true,
			errSubstr: "no expectation remaining",
		},
		{
			name: "returns_first_expected_operation",
			setup: func(m *Mock) {
				m.ExpectQuery("SELECT 1")
				m.ExpectExec("UPDATE users SET active = ? WHERE id = ?")
			},
			wantErr:  false,
			wantType: &ExpectedQuery{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()
			tt.setup(mock)

			// Act
			op, err := mock.next()

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, op)
				assert.Contains(t, err.Error(), tt.errSubstr)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, op)
			assert.IsType(t, tt.wantType, op)
		})
	}
}

func TestMockConsume(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(m *Mock)
		consumeCount  int
		wantPanic     bool
		wantRemaining int
		wantTopType   any
	}{
		{
			name: "removes_first_operation_from_queue",
			setup: func(m *Mock) {
				m.ExpectQuery("SELECT 1")
				m.ExpectExec("UPDATE users SET active = ? WHERE id = ?")
			},
			consumeCount:  1,
			wantRemaining: 1,
			wantTopType:   &ExpectedExec{},
		},
		{
			name: "supports_consuming_all_operations",
			setup: func(m *Mock) {
				m.ExpectQuery("SELECT 1")
				m.ExpectExec("DELETE FROM users WHERE id = ?")
			},
			consumeCount:  2,
			wantRemaining: 0,
		},
		{
			name:          "panics_when_consuming_empty_queue",
			setup:         func(m *Mock) {},
			consumeCount:  1,
			wantPanic:     true,
			wantRemaining: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mock := NewMock()
			tt.setup(mock)

			// Act
			if tt.wantPanic {
				assert.Panics(t, func() {
					for range tt.consumeCount {
						mock.consume()
					}
				})
				return
			}

			for range tt.consumeCount {
				mock.consume()
			}

			// Assert
			assert.Len(t, mock.ops, tt.wantRemaining)
			if tt.wantRemaining > 0 {
				require.NotNil(t, tt.wantTopType)
				assert.IsType(t, tt.wantTopType, mock.ops[0])
			}
		})
	}
}
