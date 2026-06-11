---
name: add-feature
description: Guide for adding a new feature following clean architecture and DDD patterns
---

When adding a new feature to Izavra, follow these steps in order:

## 1. Define the domain model
- Create value objects and entities in `internal/domain/<feature>/`
- Define any domain events or errors
- Write domain tests using fakes from `test/fakes/`

## 2. Define the port (interface)
- Create a new interface in `internal/ports/` if the feature needs an external capability
- The port is defined by the domain/app layer, not the adapter

## 3. Implement the application service (use case)
- Create an orchestrator in `internal/app/<feature>/`
- The use case depends on ports (interfaces), not adapters
- Write app-layer tests with fakes

## 4. Implement the adapter
- Create the concrete implementation in `internal/adapters/<technology>/`
- The adapter satisfies the port interface
- Example: `internal/adapters/apple/transcriber.go` implements `ports.Transcriber`

## 5. Wire everything together
- Register the adapter in the application composition root (`cmd/izavra/main.go`)
- Bind the use case to Wails if the UI needs it

## 6. Build the UI
- Add frontend components in `frontend/src/components/`
- Frontend calls Wails bindings only — no direct domain or app access

## Checklist
- [ ] Domain types defined with no external dependencies
- [ ] No new third-party dependencies added (stdlib preferred; wails/v3 is the only allowed external dep)
- [ ] Port interface defined in `internal/ports/`
- [ ] Use case in `internal/app/` depends only on domain + ports
- [ ] Adapter in `internal/adapters/` implements the port
- [ ] Fake in `test/fakes/` for testing (no mocks)
- [ ] Domain tests pass with fakes
- [ ] Wiring in `cmd/izavra/main.go`
- [ ] Frontend component uses Wails bindings only
