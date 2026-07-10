# Testing Standard

When adding Go tests:

- Write table-driven tests following the existing `*_test.go` patterns in the same package.
- Cover the happy path plus at least one edge case per function.
- Only run and modify tests in the target package.
- Do not change non-test code.
