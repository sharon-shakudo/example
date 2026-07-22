# common/

Shared abstractions, helpers, utilities, and reusable logic for the Phone Book
service, per guide-lines.md §9 (Guideline #8: Abstract Reusable Code into
`common/`).

## Scope

This directory holds code reused by two or more of the Go packages under `go/`
(`handlers`, `store`, `ui`). Code lives here only once it is actually shared;
no speculative abstractions (guide-lines.md §9 anti-patterns).

## Planned contents (added incrementally as duplication is detected)

- Error envelope helpers (JSON `{ "error": { "code", "message" } }`).
- JSON encode/decode helpers.
- Validation helpers (non-empty fields, UUID format).
- Logging helpers.

Each addition is made at the phase where the duplication first appears.
