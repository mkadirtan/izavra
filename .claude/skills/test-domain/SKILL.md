---
name: test-domain
description: Run domain layer tests with coverage reporting
---

Run domain layer tests — these are the most important tests in the project:

```bash
make test-domain
```

Rules for domain tests:
- Must NOT use mocks — use fakes from `test/fakes/` instead
- Must NOT depend on any external service, filesystem, or SDK
- Must run on any platform (not just macOS)
- Each test should exercise a single domain behavior or invariant

If tests fail:
1. Read the failing test to understand the expected behavior
2. Check whether the domain logic or the test needs fixing
3. Do NOT delete or skip failing tests without understanding why
