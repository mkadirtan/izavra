---
name: arch-check
description: Verify code follows clean architecture layer rules and dependency direction
---

Check architecture invariants before committing changes:

1. **Domain must have zero external imports.** Verify:
   ```bash
   go vet ./internal/domain/...
   ```
   Then manually check that domain packages import only stdlib and other domain packages — no SDK, no wails, no adapter packages.

2. **Ports must not import adapters.** Check:
   ```bash
   grep -r "adapters" internal/ports/
   ```
   This should return nothing.

3. **Adapters implement ports, not the other way around.** Each adapter struct should satisfy a port interface defined in `internal/ports/`.

4. **Frontend must not import Go internals directly.** Frontend JS should only call Wails-bound methods.

If violations are found, fix them before proceeding. The dependency direction is always: frontend → wails bindings → app → ports → domain. Adapters implement ports and sit outside this flow.
