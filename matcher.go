package sqlmock

// anyArg marks a wildcard argument matcher.
type anyArg struct{}

// AnyArg returns a wildcard matcher that accepts any argument value.
func AnyArg() any {
	return anyArg{}
}

// matchArgs compares expected and actual arguments with wildcard support.
func matchArgs(expected, actual []any) bool {
	if len(expected) == 0 {
		return true
	}
	if len(expected) != len(actual) {
		return false
	}

	for i := range expected {
		if _, ok := expected[i].(anyArg); ok {
			continue
		}
		if expected[i] != actual[i] {
			return false
		}
	}

	return true
}
