// Package sqlmock provides a lightweight SQL driver mock for testing code that uses database/sql.
package sqlmock

import "database/sql"

const driverName = "sqlmock"

// New registers the mock SQL driver and returns a DB handle with its mock state.
//
// New uses a fixed driver name ("sqlmock"), so calling it more than once in the
// same process will panic due to duplicate database/sql driver registration.
func New() (*sql.DB, *Mock, error) {
	return NewWithOptions()
}

// NewWithOptions registers the mock SQL driver and returns a DB handle with its
// configured mock state.
//
// NewWithOptions uses a fixed driver name ("sqlmock"), so calling it more than
// once in the same process will panic due to duplicate database/sql driver
// registration.
func NewWithOptions(opts ...Option) (*sql.DB, *Mock, error) {
	mock := NewMock(opts...)

	sql.Register(driverName, &Driver{
		mock: mock,
	})

	db, err := sql.Open(driverName, "")
	if err != nil {
		return nil, nil, err
	}

	return db, mock, nil
}
