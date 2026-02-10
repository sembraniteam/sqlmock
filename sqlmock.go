package sqlmock

import "database/sql"

const driverName = "sqlmock"

// New registers the mock SQL driver and returns a DB handle with its mock state.
func New() (*sql.DB, *Mock, error) {
	mock := NewMock()

	sql.Register(driverName, &Driver{
		mock: mock,
	})

	db, err := sql.Open(driverName, "")
	if err != nil {
		return nil, nil, err
	}

	return db, mock, nil
}
