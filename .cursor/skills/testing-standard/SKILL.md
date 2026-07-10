---
name: testing-standard
description: Write table-driven Go tests following package patterns, covering happy path and edge cases, scoped to the target package without changing non-test code. Use when adding or modifying Go tests, writing *_test.go files, or when the user mentions testing-standard.
disable-model-invocation: true
---

# Testing Standard

When adding Go tests: write table-driven tests following the existing *_test.go
patterns in the same package. Cover the happy path plus at least one edge case
per function. Only run and modify tests in the target package. Do not change
non-test code.
