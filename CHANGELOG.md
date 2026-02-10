# Changelog

All notable changes to this project will be documented in this file.

## [0.0.1] - 2026-02-10

### Added
- Initial minimal mock SQL driver integration via `New()` for use with `database/sql`.
- Driver and connection implementations supporting:
    - `Prepare`
    - `QueryContext`
    - `ExecContext`
- Expectation API:
    - `ExpectQuery(...).WithArgs(...).WillReturnRows(...)`
    - `ExpectExec(...).WithArgs(...).WillReturnResult(...)`
    - `ExpectationsWereMet()` to verify all expectations are fulfilled.
- In-memory rows helper via `NewRows(...).AddRow(...)`.
- Argument matchers:
    - `AnyArg()` for wildcard argument matching.
    - `AnyArgOf[T]()` for type-based wildcard matching.
    - Explicit panic guard for `AnyArgOf[any]()` with guidance to use `AnyArg()` instead.
- Statement support with `Stmt.Exec` and `Stmt.Query` delegating to connection execution paths.

### Testing
- Added unit tests covering core execution paths, expectation matching, argument matchers, and statement delegation.
- Test cases include success scenarios, mismatch failures, and matcher misuse panic validation.

### Documentation
- Added initial `README.md` with installation steps and basic usage examples.
