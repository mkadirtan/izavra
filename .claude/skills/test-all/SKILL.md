---
name: test-all
description: Run all tests across domain, app, and integration layers
---

Run the full test suite:

```bash
# Domain + app layer (cross-platform)
make test

# Integration tests (macOS only, requires hardware + permissions)
make test-integration
```

Integration tests require macOS and appropriate permissions. If running on non-macOS or without hardware access, integration tests will be skipped.

To check coverage for the domain layer specifically:

```bash
make cover
```
