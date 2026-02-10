package sqlmock

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMock(t *testing.T) {
	tests := []struct {
		name           string
		createTwice    bool
		wantQueriesLen int
		wantExecsLen   int
		wantDistinct   bool
	}{
		{
			name:           "initializes_empty_expectation_queues",
			createTwice:    false,
			wantQueriesLen: 0,
			wantExecsLen:   0,
			wantDistinct:   false,
		},
		{
			name:           "returns_distinct_instances_for_each_call",
			createTwice:    true,
			wantQueriesLen: 0,
			wantExecsLen:   0,
			wantDistinct:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			var second *Mock

			// Act
			first := NewMock()
			if tt.createTwice {
				second = NewMock()
			}

			// Assert
			require.NotNil(t, first)
			assert.Len(t, first.queries, tt.wantQueriesLen)
			assert.Len(t, first.execs, tt.wantExecsLen)

			// Ensure mutex is initialized and usable.
			first.mu.Lock()
			first.mu.Unlock()

			if tt.wantDistinct {
				require.NotNil(t, second)
				assert.NotSame(t, first, second)
			}
		})
	}
}
