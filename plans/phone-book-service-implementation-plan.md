# Phone Book Service — Implementation Plan

**Plan classification (guide-lines.md §10):** App integration (frontend + backend service + data layer).

**Source of truth:** This file. Per guide-lines.md, the chat is for exploration; this document is the durable source of truth. All decisions below are binding once approved.

---

## Goal

Deliver a phone book service composed of:
- A **backend service** exposing REST endpoints for phone-book entries, persisted in **SQLite**.
- A **frontend** that displays the list of phone entries and supports **add / edit / delete** actions.

The service runs on Kubernetes and is validated against a KIND testbed before rollout.

## Scope

- Backend: CRUD endpoints over a single `phone_book_entries` table in SQLite.
- Frontend: single-page UI listing entries with add/edit/delete controls.
- Container images, Kubernetes manifests, KIND testbed, integration tests.
- Contract-first definition under `proto/` (source of truth for the API).

## Non-Goals

- Authentication / authorization / multi-tenancy.
- Sync, import/export, CSV, contacts merging, deduplication.
- Pagination/search/filtering beyond a simple list (not required by the ask).
- Mobile-native clients; a single web UI only.
- High-availability clustering of SQLite (single embedded instance on a volume).

## Assumptions

- A1. Repository, branch, and root directory are established: `github.com/sharon-shakudo/example`, branch `main`, root `/workspace/example` (per guide-lines.md §2).
- A2. The workspace-5080 pod can build container images and run KIND.
- A3. SQLite is acceptable as the sole persistence layer (embedded, file-backed by a PVC).
- A4. Only one writer (the backend pod) accesses the SQLite file at a time.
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
│   └── phone_book.yaml                                 # OpenAPI/contract (Q2)
├── k8s/                                                # production-compatible manifests
│   ├── namespace.yaml
│   ├── backend-deployment.yaml
│   ├── backend-service.yaml
│   ├── frontend-deployment.yaml
│   ├── frontend-service.yaml
│   └── sqlite-pvc.yaml
├── kind/                                               # testbed (guide-lines.md §5)
│   ├── kind-config.yaml                                # 3 control-plane + 3 worker
│   ├── start.sh
│   └── stop.sh
├── phone-book-backend/                                 # backend service
│   ├── Dockerfile
│   ├── build.sh
│   └── src/                                            # language-specific (Q1)
├── phone-book-frontend/                                # frontend service
│   ├── Dockerfile
│   ├── build.sh
│   └── src/                                            # separate JS/CSS/HTML (§3)
└── common/                                             # shared abstractions (§9)
    └── README.md
```

**File rules (guide-lines.md §3):** every source file ≤ 500 lines; no inline JS/CSS in HTML; one language package per logical concern.

## Required Implementation Areas (guide-lines.md §4 — grand plan)

This is a **grand plan** (multiple components). Per §4, each component requires its own detailed implementation plan with a per-component approval gate before any code is written for it:

1. **Backend component** → `plans/phone-book-backend-implementation-plan.md`
   - REST endpoints, SQLite schema/migrations, connection pooling, error envelopes.
2. **Frontend component** → `plans/phone-book-frontend-implementation-plan.md`
   - Entry list view, add/edit/delete flows, API client, build/bundling.
3. **Testbed + manifests** → covered in the backend component plan (KIND + k8s/).

## Decisions (guide-lines.md §1, §14)

- **D1 — Classification:** App integration (§10).
- **D2 — Grand plan:** Two component plans required (§4); no code until each component plan is approved.
- **D3 — Language gate (§6):** Target language(s) are **NOT chosen** in this plan. Per §6, the user must explicitly approve the target language(s) after this plan is approved and before any code is written. Tracked as Open Question Q1.
- **D4 — Persistence:** Embedded SQLite on a PVC; single writer; WAL mode enabled for concurrency safety.
- **D5 — No fallbacks (§8):** No silent fallbacks. Invalid input, missing DB, or failed binds fail fast with explicit error envelopes. Any fallback requires double confirmation.
- **D6 — Source discipline (§3):** 500-line file limit; separate JS/CSS/HTML files; no inline styles or scripts.
- **D7 — Git workflow:** Branches `NNN-phone-book-*` (git-workflow skill); commits `[subfolder] description`; push to `main` only after validation unless the user directs otherwise.
- **D8 — Contracts (§14):** API is sourced from `proto/`; backend and frontend both generate/bind from it. No hand-typed duplicate contracts.

## Open Questions (guide-lines.md §1, §22)

These **must be resolved before implementation can proceed**. Each is a gate.

- **Q1 (§6 language gate — BLOCKING):** Which target language(s) for backend and frontend?
  - Backend candidates: Go, Rust, Node.js/TypeScript, Python.
  - Frontend candidates: vanilla JS/TS, or a framework (React/Vue/Svelte).
  - Default proposal if none preferred: backend in **Go**, frontend in **vanilla TypeScript**.
- **Q2 (contract format):** OpenAPI 3.x YAML under `proto/phone_book.yaml`, or Protobuf? Default proposal: **OpenAPI 3.1 YAML**.
- **Q3 (frontend serving):** Serve frontend as static files from the backend container, or as a separate Kubernetes Service + Deployment? Default proposal: **separate Deployment + Service** for clean separation.
- **Q4 (entry fields):** Proposed schema: `id` (UUID, PK), `name` (text, required), `phone_number` (text, required). Add `created_at`/`updated_at`? Add `email`/`label`? Default proposal: **id, name, phone_number, created_at, updated_at**.
- **Q5 (testbed):** Is KIND already installed on workspace-5080, or must `kind/` provision it? Default proposal: **`kind/start.sh` installs KIND if absent**.

## Proposed API Contract (subject to Q2; provisional, sourced from `proto/`)

| Method | Path | Body | Response | Description |
|---|---|---|---|---|
| GET | `/entries` | — | `200` array of Entry | List all phone entries |
| POST | `/entries` | `{name, phone_number}` | `201` Entry | Add a new entry |
| GET | `/entries/{id}` | — | `200` Entry | Fetch one entry |
| PUT | `/entries/{id}` | `{name, phone_number}` | `200` Entry | Edit an entry |
| DELETE | `/entries/{id}` | — | `204` | Delete an entry |

**Entry shape (provisional, subject to Q4):**
```json
{ "id": "uuid", "name": "string", "phone_number": "string", "created_at": "iso8601", "updated_at": "iso8601" }
```

**Errors (guide-lines.md §14):** all non-2xx return a JSON error envelope `{ "error": { "code": "string", "message": "string" } }`; no HTML error pages.

## Phases (guide-lines.md §12 — phased delivery)

Each phase has an explicit verification step. No phase begins until the prior phase is verified.

### P0 — Discovery & Plan Approval
- Write this grand plan.
- Resolve Open Questions Q1–Q5 with the user.
- **Verify:** user explicitly approves this plan; all Q1–Q5 answers recorded in a Decision Log update.

### P1 — Component Plans & Language Gate (§4, §6)
- Write `plans/phone-book-backend-implementation-plan.md` (endpoints, SQLite schema, migrations, WAL, error envelopes, Dockerfile, k8s manifests, KIND setup).
- Write `plans/phone-book-frontend-implementation-plan.md` (list view, add/edit/delete flows, API client, build, Dockerfile, k8s manifests).
- Obtain explicit user approval of target language(s) (Q1) — **this is the §6 gate; no code is written in this phase.**
- **Verify:** both component plans committed under `plans/`; user confirms language choice in writing.

### P2 — Foundation
- Create `proto/phone_book.yaml` (contract source of truth).
- Create directory skeleton: `proto/`, `k8s/`, `kind/`, `phone-book-backend/`, `phone-book-frontend/`, `common/`.
- Create `kind/{kind-config.yaml,start.sh,stop.sh}` (3 control-plane + 3 worker, §5).
- **Verify:** `kind/start.sh` brings up a cluster; `kind/stop.sh` tears it down; `git status` shows the skeleton committed.

### P3 — Core Behavior
- Backend: implement CRUD endpoints per contract; SQLite schema + migrations; WAL mode; bind contract from `proto/`.
- Frontend: implement list view + add/edit/delete; bind to contract; separate JS/CSS/HTML.
- Container images build (`phone-book-backend/build.sh`, `phone-book-frontend/build.sh`).
- **Verify:** unit tests for backend handlers + frontend flows pass; `curl` against a local backend round-trips a full create/read/update/delete cycle.

### P4 — Safety & Failure Handling (§8, §14)
- Input validation, error envelopes, timeouts on all I/O, idempotency of DELETE/PUT by id.
- Fail-fast on missing DB file or failed migration; no silent fallbacks.
- **Verify:** failure-injection tests (bad input, missing DB, concurrent writes) produce explicit errors, not silent successes.

### P5 — Observability & Ops (§15)
- Health/readiness probes on backend; liveness on frontend.
- Structured logs; basic metrics (request count, error count) exposed at `/metrics` or equivalent.
- k8s manifests include probes, resources, and a PVC for SQLite.
- **Verify:** `kubectl describe` shows probes ready; logs are structured; metrics endpoint returns data.

### P6 — Validation & Rollout (§5, §17, §18)
- Integration tests on KIND: deploy manifests, run full add/edit/delete flow from frontend to backend to SQLite, assert persistence across pod restart.
- Top-level `all-tests` suite; teardown on failure/timeout (§5).
- Rollout to target environment; rollback procedure documented and tested.
- **Verify:** `all-tests` passes on KIND; rollback drill succeeds (delete deployment, re-apply, data intact from PVC).

## Validation Strategy (guide-lines.md §17)

- **Static:** lint + type-check backend and frontend; validate `proto/` contract; validate k8s manifests.
- **Unit:** backend handler tests (per endpoint), frontend component/flow tests, SQLite migration tests.
- **Integration (KIND, §5):** deploy all manifests to the 3+3 KIND cluster; exercise the full add/edit/delete flow end-to-end; assert data persists across a backend pod restart (PVC).
- **Failure:** invalid payloads, duplicate ids, missing DB, concurrent writes → explicit error envelopes, no silent fallbacks.
- **Ops:** probes pass under load; logs structured; metrics scrapeable.
- **Rollout/rollback:** rollback drill destroys and re-applies deployments, verifying PVC-backed data survives.

## Rollout / Rollback (guide-lines.md §18)

- **Rollout:** build images → push to registry → `kubectl apply -f k8s/` → verify probes → route traffic.
- **Rollback:** `kubectl rollout undo` per Deployment; if schema migration occurred, restore SQLite file from PVC snapshot/backup taken pre-deploy (§15: backup before modify).
- **Data safety:** SQLite file lives on a PVC; backups are taken before any migration; rollback never deletes the PVC unless explicitly confirmed.

## Risks (guide-lines.md §1)

- **R1 — Language gate stalls code (§6):** If Q1 is unanswered, no code can be written. *Mitigation:* resolve Q1 at P0/P1 boundary.
- **R2 — SQLite write contention:** Concurrent writes can serialize. *Mitigation:* single writer (A4), WAL mode (D4), short transactions.
- **R3 — Contract drift:** Backend/frontend diverge from `proto/`. *Mitigation:* both bind from `proto/`; CI checks generated code is up to date (D8).
- **R4 — KIND unavailable on workspace:** Tests can't run. *Mitigation:* `kind/start.sh` installs KIND if missing (Q5); fall back is explicit and requires confirmation (§8).
- **R5 — SQLite volume rollback complexity:** Migrations complicate rollback. *Mitigation:* backup before migrate; keep migrations additive and reversible.

## Current Checkpoint (guide-lines.md §1)

- **Status:** Grand plan drafted. Awaiting user approval of this plan AND answers to Open Questions Q1–Q5.
- **Gates before any code (guide-lines.md §6):**
  1. User approves this grand plan.
  2. User resolves Q1 (target language(s)) — the §6 language gate.
  3. Component plans (P1) are written and approved per component.
- **Next action (on user approval):** proceed to P1 — write `phone-book-backend-implementation-plan.md` and `phone-book-frontend-implementation-plan.md`.

---

*This plan follows `plans/guide-lines.md`. No code will be written until the plan is approved and the §6 language gate (Q1) is cleared.*
