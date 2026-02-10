package sqlmock

import "sync"

// Mock stores query and exec expectations for a mock SQL session.
type Mock struct {
	mu      sync.Mutex
	queries []*ExpectedQuery
	execs   []*ExpectedExec
}

// NewMock creates an empty mock expectation registry.
func NewMock() *Mock {
	return &Mock{}
}
