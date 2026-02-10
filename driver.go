package sqlmock

import "database/sql/driver"

// Driver implements driver.Driver and creates mock-backed connections.
type Driver struct {
	mock *Mock
}

// Open returns a connection that shares the driver's mock state.
func (d *Driver) Open(name string) (driver.Conn, error) {
	return &Conn{
		mock: d.mock,
	}, nil
}
