# Phone Book Service — Implementation Plan

**Plan classification (guide-lines.md §10):** App integration (frontend + backend service + data layer).

**Source of truth:** This file. Per guide-lines.md, the chat is for exploration; this document is the durable source of truth. All decisions below are binding once approved.

---

## Goal

Deliver a phone book service composed of:
- A **backend service** (Go) exposing REST endpoints for phone-book entries, persisted in **SQLite**.
- A **frontend** (vanilla TypeScript) that displays the list of phone entries and supports **add / edit / delete** actions.

The frontend is served as **static files from the backend** (single binary). The service runs directly on workspace-5080 and is tested locally — no Kubernetes/KIND deployment.

## Scope

- Backend: CRUD endpoints over a single `phone_book_entries` table in SQLite.
- Frontend: single-page UI listing entries with add/edit/delete controls.
- OpenAPI contract under `proto/` (source of truth for the API).
- Workspace-local integration tests (no KIND — per user direction).

## Non-Goals

- Authentication / authorization / multi-tenancy.
- Sync, import/export, CSV, contacts merging, deduplication.
- Pagination/search/filtering beyond a simple list (not required by the ask).
- Mobile-native clients; a single web UI only.
- High-availability clustering of SQLite (single embedded instance).
- Kubernetes deployment / KIND testbed (user: "this is working on a workspace, not a VM").
- Container images / Dockerfiles (workspace-local execution; can be added later if needed).

## Assumptions

- A1. Repository, branch, and root directory are established: `github.com/sharon-shakudo/example`, branch `main`, root `/workspace/example` (per guide-lines.md §2).
- A2. Workspace-5080 has Go (1.21+) and a C toolchain available for SQLite CGo bindings (or a pure-Go SQLite driver is used).
- A3. SQLite is acceptable as the sole persistence layer (embedded, file-backed on the workspace filesystem).
- A4. Only one writer (the backend process) accesses the SQLite file at a time.
- A5. No external secrets or cloud credentials are required for this service.

## Implementation Location (guide-lines.md §2)

- **Repository:** `github.com/sharon-shakudo/example`
- **Branch:** `main` (feature work on `NNN-phone-book-*` branches per git-workflow skill; see Decisions)
- **Root directory:** `/workspace/example` on workspace-5080 (`0723fe77`)
- **Plan location:** `plans/phone-book-service-implementation-plan.md` (this file)

## Plan-Derived Directory Layout (guide-lines.md §2, §3, §9)

```
/workspace/example/
├── plans/
│   ├── guide-lines.md                                  # existing
│   ├── phone-book-service-implementation-plan.md       # this file (grand plan)
│   ├── phone-book-backend-implementation-plan.md       # component plan (P1)
│   └── phone-book-frontend-implementation-plan.md      # component plan (P1)
├── proto/                                              # API contract source of truth
│   └── phone_book.yaml                                 # OpenAPI 3.1 (Q2 resolved)
├── go/                                                 # Go backend source (Q1 resolved)
│   ├── go.mod
│   ├── main.go                                         # entrypoint, serves static + API
│   ├── handlers/                                       # HTTP handlers per endpoint
│   ├── store/                                          # SQLite layer (WAL, migrations)
│   └── static/                                         # embedded frontend assets (built)
├── phone-book-frontend/                                # frontend source
│   ├── build.sh                                        # builds static assets -> go/static/
│   └── src/                                            # separate HTML/CSS/TS (§3)
│       ├── index.html
│       ├── styles.css
│       └── app.ts
└── common/                                             # shared abstractions (§9)
    └── README.md
```

**File rules (guide-lines.md §3):** every source file ≤ 500 lines; no inline JS/CSS in HTML; one package per logical concern. Frontend assets are embedded into the Go binary via `go:embed` and served by the backend — no separate frontend deployment.

## Required Implementation Areas (guide-lines.md §4 — grand plan)

This is a **grand plan** (multiple components). Per §4, each component requires its own detailed implementation plan with a per-component approval gate before any code is written for it:

1. **Backend component** → `plans/phone-book-backend-implementation-plan.md`
   - Go REST handlers, SQLite schema/migrations, WAL mode, error envelopes, static asset serving, `go:embed`.
2. **Frontend component** → `plans/phone-book-frontend-implementation-plan.md`
   - Entry list view, add/edit/delete flows, API client, TypeScript build → static assets consumed by backend.
3. **Contract + integration tests** → covered across both component plans (`proto/` + workspace-local test suite).

## Decisions (guide-lines.md §1, §14)

- **D1 — Classification:** App integration (§10).
- **D2 — Grand plan:** Two component plans required (§4); no code until each component plan is approved.
- **D3 — Language gate (§6) — CLEARED:** Backend in **Go**; frontend in **vanilla TypeScript**. User explicitly approved (Q1). The §6 language gate is now satisfied.
- **D4 — Persistence:** Embedded SQLite on the workspace filesystem; single writer; WAL mode enabled for concurrency safety.
- **D5 — No fallbacks (§8):** No silent fallbacks. Invalid input, missing DB, or failed binds fail fast with explicit error envelopes. Any fallback requires double confirmation.
- **D6 — Source discipline (§3):** 500-line file limit; separate JS/CSS/HTML files; no inline styles or scripts.
- **D7 — Git workflow:** Branches `NNN-phone-book-*` (git-workflow skill); commits `[subfolder] description`; push to `main` after validation.
- **D8 — Contracts (§14):** API is sourced from `proto/phone_book.yaml` (OpenAPI 3.1); backend and frontend both bind from it. No hand-typed duplicate contracts.
- **D9 — Frontend serving (Q3 resolved):** Frontend is served as **static files from the backend** via `go:embed`. Single Go binary, single process, single port. No separate frontend deployment/service.
- **D10 — No KIND / no Kubernetes (Q5 resolved):** Per explicit user direction, this app runs directly on workspace-5080 and is tested locally. No `kind/` testbed, no `k8s/` manifests. This overrides guide-lines.md §5 for this app only, by explicit user confirmation. Testing is workspace-local (`go test` + local server + `curl`/HTTP checks).

## Open Questions (guide-lines.md §1, §22) — ALL RESOLVED

- **Q1 (§6 language gate) — RESOLVED:** Backend = **Go**; Frontend = **vanilla TypeScript**. Language gate cleared.
- **Q2 (contract format) — RESOLVED:** **OpenAPI 3.1 YAML** under `proto/phone_book.yaml` (default accepted).
- **Q3 (frontend serving) — RESOLVED:** **Static files served from the backend** (single binary via `go:embed`).
- **Q4 (entry fields) — RESOLVED:** **`id`, `name`, `phone_number`, `created_at`, `updated_at`** (default accepted).
- **Q5 (testbed) — RESOLVED:** **No KIND.** Workspace-local testing only; the app runs on workspace-5080, not a VM/K8s cluster.

No open questions remain. All gates for proceeding to P1 are cleared.

## API Contract (sourced from `proto/phone_book.yaml`, OpenAPI 3.1)

| Method | Path | Body | Response | Description |
|---|---|---|---|---|
| GET | `/entries` | — | `200` array of Entry | List all phone entries |
| POST | `/entries` | `{name, phone_number}` | `201` Entry | Add a new entry |
| GET | `/entries/{id}` | — | `200` Entry | Fetch one entry |
| PUT | `/entries/{id}` | `{name, phone_number}` | `200` Entry | Edit an entry |
| DELETE | `/entries/{id}` | — | `204` | Delete an entry |

**Entry shape (Q4 resolved):**
```json
{ "id": "uuid", "name": "string", "phone_number": "string", "created_at": "iso8601", "updated_at": "iso8601" }
```

**Errors (guide-lines.md §14):** all non-2xx return a JSON error envelope `{ "error": { "code": "string", "message": "string" } }`; no HTML error pages.

## Phases (guide-lines.md §12 — phased delivery)

Each phase has an explicit verification step. No phase begins until the prior phase is verified.

### P0 — Discovery & Plan Approval
- Write this grand plan.
- Resolve Open Questions Q1–Q5 with the user. ✅ All resolved (see above).
- **Verify:** user explicitly approves this plan; all Q1–Q5 answers recorded. ✅ Language gate cleared.

### P1 — Component Plans (§4)
- Write `plans/phone-book-backend-implementation-plan.md` (Go endpoints, SQLite schema/migrations, WAL, error envelopes, `go:embed` static serving, workspace-local test plan).
- Write `plans/phone-book-frontend-implementation-plan.md` (list view, add/edit/delete flows, API client, TypeScript build → `go/static/`).
- Language gate (§6) already cleared (D3); no additional approval needed before code.
- **Verify:** both component plans committed under `plans/`; user confirms readiness to implement.

### P2 — Foundation
- Create `proto/phone_book.yaml` (OpenAPI 3.1 contract — source of truth).
- Create directory skeleton: `proto/`, `go/` (with `go.mod`), `phone-book-frontend/src/`, `common/`.
- Initialize Go module; add SQLite driver dependency.
- **Verify:** `go build ./...` succeeds with a stub `main.go`; `git status` shows the skeleton committed.

### P3 — Core Behavior
- Backend: implement CRUD handlers per contract; SQLite schema + migrations; WAL mode; embed frontend assets via `go:embed`; serve static files at `/` and API at `/entries`.
- Frontend: implement list view + add/edit/delete in TypeScript; build script `phone-book-frontend/build.sh` outputs to `go/static/`.
- **Verify:** `go test ./...` passes for backend handler unit tests; start the binary on the workspace and `curl` a full create/read/update/delete cycle against `localhost`.

### P4 — Safety & Failure Handling (§8, §14)
- Input validation, error envelopes, timeouts on all I/O, idempotency of DELETE/PUT by id.
- Fail-fast on missing DB file or failed migration; no silent fallbacks.
- **Verify:** failure-injection tests (bad input, missing DB, concurrent writes) produce explicit errors, not silent successes.

### P5 — Observability & Ops
- Health/readiness endpoint (`/healthz`).
- Structured logs (JSON to stdout); basic request/error counts.
- **Verify:** `/healthz` returns 200; logs are structured JSON; a local smoke test shows counts incrementing.

### P6 — Validation (workspace-local; no KIND per D10)
- Integration test: start the backend binary on the workspace, exercise the full add/edit/delete flow from the frontend UI (or scripted HTTP client) to the backend to SQLite; assert persistence across a process restart (SQLite file survives).
- Top-level `go test ./...` suite including integration tests; teardown of test DB on completion.
- **Verify:** full test suite passes on workspace-5080; restart the process and confirm previously created entries persist.

## Validation Strategy (guide-lines.md §17; D10 — workspace-local, no KIND)

- **Static:** `go vet` + `gofmt` check; TypeScript type-check; validate `proto/phone_book.yaml` against OpenAPI 3.1 schema.
- **Unit:** Go handler tests (per endpoint), SQLite migration/store tests, frontend flow tests.
- **Integration (workspace-local):** start the backend binary on workspace-5080; exercise the full add/edit/delete flow end-to-end via HTTP; assert data persists across a process restart (SQLite file on disk).
- **Failure:** invalid payloads, duplicate ids, missing DB, concurrent writes → explicit error envelopes, no silent fallbacks.
- **Ops:** `/healthz` returns 200 under normal operation; structured logs emitted.

## Rollout / Rollback (guide-lines.md §18)

- **Rollout:** build frontend assets (`phone-book-frontend/build.sh`) → build Go binary (`go build`) → run the binary on the workspace serving on a local port.
- **Rollback:** stop the process, `git checkout` the previous commit, rebuild and restart. SQLite file on disk is preserved across rollback (additive migrations only; no destructive schema changes without backup).
- **Data safety:** SQLite file lives on the workspace filesystem; backup the `.db` file before any migration; rollback never deletes the DB file unless explicitly confirmed.

## Risks (guide-lines.md §1)

- **R1 — Language gate:** ✅ Resolved (D3). Go + TypeScript approved.
- **R2 — SQLite write contention:** Concurrent writes can serialize. *Mitigation:* single writer (A4), WAL mode (D4), short transactions.
- **R3 — Contract drift:** Backend/frontend diverge from `proto/`. *Mitigation:* both bind from `proto/phone_book.yaml`; a check verifies generated/bound code matches the contract (D8).
- **R4 — SQLite CGo toolchain:** If the chosen SQLite driver requires CGo, the workspace must have a C compiler. *Mitigation:* confirm toolchain at P2; if absent, use a pure-Go SQLite driver (e.g. `modernc.org/sqlite`) — this is a tooling choice, not a fallback, and will be noted in the backend component plan.
- **R5 — No K8s/KIND validation:** Workspace-local testing does not catch Kubernetes-specific issues (probes, volumes, scheduling). *Mitigation:* accepted per user direction (D10); K8s deployment is a non-goal for this app. If K8s deployment is needed later, a separate plan will add `k8s/` + KIND per guide-lines §5.

## Current Checkpoint (guide-lines.md §1)

- **Status:** Grand plan updated with all Open Questions (Q1–Q5) resolved. Language gate (§6) cleared.
- **Gates cleared:**
  1. ✅ User approved the plan direction and answered Q1–Q5.
  2. ✅ Language gate (Q1) cleared — Go backend, TypeScript frontend.
- **Remaining gate before code:** component plans (P1) must be written and approved per component (guide-lines.md §4).
- **Next action:** proceed to P1 — write `phone-book-backend-implementation-plan.md` and `phone-book-frontend-implementation-plan.md`.

---

*This plan follows `plans/guide-lines.md`. All open questions are resolved and the §6 language gate is cleared. Next step: write the per-component implementation plans (P1) before any code is written.*
