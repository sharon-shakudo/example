# Phone Book Service — Implementation Plan

**Plan classification (guide-lines.md §10):** App integration (frontend + backend service + data layer).

**Source of truth:** This file. Per guide-lines.md, the chat is for exploration; this document is the durable source of truth. All decisions below are binding once approved.

---

## Goal

Deliver a phone book service composed of:
- A **backend service** (Go) exposing REST endpoints for phone-book entries, persisted in **SQLite** (pure-Go driver).
- A **frontend** rendered server-side from Go structs with JSON tags — no separate frontend build, no `go:embed`, no client-side framework.

The service is tested locally on workspace-5080 (API-level tests only) and deployed to Kubernetes using a user-provided kubeconfig. No KIND testbed.

## Scope

- Backend: CRUD endpoints over a single `phone_book_entries` table in SQLite (pure-Go `modernc.org/sqlite`, no CGo).
- Frontend: server-side rendered HTML from Go structs annotated with JSON tags; list view with add/edit/delete.
- OpenAPI contract under `proto/` (source of truth for the API).
- Workspace-local API tests (`go test`); K8s deployment via user-provided kubeconfig.

## Non-Goals

- Authentication / authorization / multi-tenancy.
- Sync, import/export, CSV, contacts merging, deduplication.
- Pagination/search/filtering beyond a simple list (not required by the ask).
- Mobile-native clients; a single web UI only.
- High-availability clustering of SQLite (single embedded instance).
- KIND testbed (user: "this is working on a workspace, not a VM").
- Client-side JS framework / SPA / TypeScript build pipeline (user: "just use Go structs annotated with json for the UI").
- Connection pooling (user: "this is a demo app, no need for connection pool").
- Browser/UI-level automated tests (user: "test only the backend API").
- `go:embed` of frontend assets (user: "why do you need go:embed???" — not needed with server-side rendering).

## Assumptions

- A1. Repository, branch, and root directory are established: `github.com/sharon-shakudo/example`, branch `main`, root `/workspace/example` (per guide-lines.md §2).
- A2. Workspace-5080 toolchain is present: Go 1.26.5 (`/shakudo/bin/go`), kubectl 1.36.2, Ubuntu 24.04 x86_64. ✅ Verified.
- A3. SQLite is acceptable as the sole persistence layer (embedded, file-backed).
- A4. Only one writer (the backend process) accesses the SQLite file at a time.
- A5. The user will provide a kubeconfig for the deployment target cluster.
- A6. Pure-Go `modernc.org/sqlite` is used — no C compiler required.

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
├── go/                                                 # Go service source (Q1 resolved)
│   ├── go.mod
│   ├── main.go                                         # entrypoint: API + server-side rendered UI
│   ├── handlers/                                       # HTTP handlers per endpoint
│   ├── store/                                          # SQLite layer (pure-Go, migrations)
│   ├── ui/                                             # server-side rendered views (Go structs + JSON tags)
│   └── static/                                         # optional static assets (CSS only, served directly)
├── k8s/                                                # deployment manifests (user-provided kubeconfig target)
│   ├── namespace.yaml
│   ├── deployment.yaml
│   ├── service.yaml
│   └── sqlite-pvc.yaml
└── common/                                             # shared abstractions (§9)
    └── README.md
```

**File rules (guide-lines.md §3):** every source file ≤ 500 lines; no inline JS/CSS in HTML; one package per logical concern. The UI is rendered server-side by Go handlers returning HTML from structs with JSON tags — no client-side build step, no embedded assets.

## Required Implementation Areas (guide-lines.md §4 — grand plan)

This is a **grand plan** (multiple components). Per §4, each component requires its own detailed implementation plan with a per-component approval gate before any code is written for it:

1. **Backend component** → `plans/phone-book-backend-implementation-plan.md`
   - Go REST handlers, SQLite schema/migrations (pure-Go `modernc.org/sqlite`), WAL mode, error envelopes, server-side rendered UI (Go structs + JSON tags), `/healthz`.
2. **Frontend/UI component** → `plans/phone-book-frontend-implementation-plan.md`
   - Server-side rendered entry list view with add/edit/delete, rendered from Go structs with JSON tags; minimal CSS (separate file, no inline).
3. **Deployment** → covered in the backend component plan (`k8s/` manifests applied via user-provided kubeconfig).

## Decisions (guide-lines.md §1, §14)

- **D1 — Classification:** App integration (§10).
- **D2 — Grand plan:** Two component plans required (§4); no code until each component plan is approved.
- **D3 — Language gate (§6) — CLEARED:** Backend in **Go**; UI rendered server-side from **Go structs with JSON tags** (no client-side framework). User explicitly approved (Q1). The §6 language gate is satisfied.
- **D4 — Persistence:** Embedded SQLite via **pure-Go `modernc.org/sqlite`** (no CGo, no C compiler); single writer; WAL mode.
- **D5 — No connection pool (user direction):** Demo app — use a single DB connection (`db.SetMaxOpenConns(1)` is acceptable, or open/execute per request). No pooling concerns.
- **D6 — No `go:embed` (user direction):** Frontend is server-side rendered from Go structs; no static asset embedding needed.
- **D7 — Server-side rendered UI (user direction):** Go structs annotated with JSON tags drive the UI rendering; handlers return HTML directly. No TypeScript, no SPA, no client-side build.
- **D8 — API-only testing (user direction):** Tests cover backend API endpoints only (`go test` + HTTP checks via `net/http/httptest` + `curl`). No browser/UI automation.
- **D9 — No fallbacks (§8):** No silent fallbacks. Invalid input, missing DB, or failed binds fail fast with explicit error envelopes. Any fallback requires double confirmation.
- **D10 — Source discipline (§3):** 500-line file limit; no inline JS/CSS in HTML; one package per logical concern.
- **D11 — Git workflow:** Branches `NNN-phone-book-*` (git-workflow skill); commits `[subfolder] description`; push to `main` after validation.
- **D12 — Contracts (§14):** API is sourced from `proto/phone_book.yaml` (OpenAPI 3.1); backend handlers conform to it. For a demo app with server-side rendering, codegen is optional — the OpenAPI file is the reference spec the code is written to match.
- **D13 — Deployment target (user direction):** Deploy to Kubernetes via a **user-provided kubeconfig**. `k8s/` manifests are production-compatible. No KIND for testing — testing is workspace-local API tests; deployment is direct `kubectl apply` against the user's cluster.
- **D14 — Toolchain (verified):** Go 1.26.5 + kubectl 1.36.2 already present on workspace-5080. No installation required.
- **D15 — HTTP server:** Go standard library `net/http` with `http.ServeMux` (Go 1.22+ method+path patterns). No web framework (gin/echo/chi/fiber). Only non-stdlib dependency is `modernc.org/sqlite` (D4).
- **D16 — Checkpoint-gated execution:** Each phase below ends with an explicit checkpoint: **verify → report to user → wait for explicit go-ahead** before starting the next phase. No phase auto-advances. This raises one-shot confidence by localizing failures to a single phase.

## Open Questions (guide-lines.md §1, §22) — ALL RESOLVED

- **Q1 (§6 language gate) — RESOLVED:** Backend = **Go**; UI = **server-side rendered from Go structs with JSON tags**. Language gate cleared.
- **Q2 (contract format) — RESOLVED:** **OpenAPI 3.1 YAML** under `proto/phone_book.yaml` (default accepted).
- **Q3 (frontend serving) — RESOLVED:** **Server-side rendered from Go structs** — no `go:embed`, no static file serving, no separate frontend build.
- **Q4 (entry fields) — RESOLVED:** **`id`, `name`, `phone_number`, `created_at`, `updated_at`** (default accepted).
- **Q5 (testbed) — RESOLVED:** **No KIND.** Workspace-local API tests only. Deployment via user-provided kubeconfig.
- **Q6 (toolchain) — RESOLVED:** Go 1.26.5 + kubectl 1.36.2 already installed; no installation needed.

No open questions remain. All gates for proceeding to P1 are cleared.

## API Contract (sourced from `proto/phone_book.yaml`, OpenAPI 3.1)

| Method | Path | Body | Response | Description |
|---|---|---|---|---|
| GET | `/entries` | — | `200` array of Entry | List all phone entries |
| POST | `/entries` | `{name, phone_number}` | `201` Entry | Add a new entry |
| GET | `/entries/{id}` | — | `200` Entry | Fetch one entry |
| PUT | `/entries/{id}` | `{name, phone_number}` | `200` Entry | Edit an entry |
| DELETE | `/entries/{id}` | — | `204` | Delete an entry |
| GET | `/` | — | `200` text/html | Server-side rendered list UI |
| GET | `/healthz` | — | `200` | Health check |

**Entry shape (Q4 resolved):**
```json
{ "id": "uuid", "name": "string", "phone_number": "string", "created_at": "iso8601", "updated_at": "iso8601" }
```

**Errors (guide-lines.md §14):** all non-2xx return a JSON error envelope `{ "error": { "code": "string", "message": "string" } }`; no HTML error pages.

## Phases (guide-lines.md §12 — phased delivery, checkpoint-gated per D16)

**Checkpoint protocol (D16):** every phase ends with **verify → report to user → wait for explicit go-ahead**. No phase auto-advances to the next. This localizes failures and raises one-shot confidence. Phase numbering uses a base letter for the stage and a suffix for the sub-step.

### P0 — Discovery & Plan Approval ✅ DONE
- Write this grand plan; resolve Open Questions Q1–Q6. ✅ All resolved.
- **Checkpoint:** user approved the plan; language gate cleared. ✅ Passed.

### P1 — Component Plan (§4)
- Write `plans/phone-book-backend-implementation-plan.md` covering: Go `net/http`+`ServeMux` endpoints (D15), pure-Go `modernc.org/sqlite` schema/migrations (D4), WAL + single connection (D5), server-side rendered UI from Go structs with JSON tags (D7), `/healthz`, error envelopes, k8s manifests, workspace-local API test plan (D8). No separate frontend component plan — UI is server-side rendered (D7), so the frontend is absorbed into the backend plan.
- Language gate (§6) already cleared (D3).
- **Checkpoint:** component plan committed under `plans/`. Report to user. **Wait for go-ahead** before P2.

### P2a — Foundation: repo skeleton + Go module
- Create directory skeleton: `proto/`, `go/` (with `go.mod`), `go/handlers/`, `go/store/`, `go/ui/`, `k8s/`, `common/`. Add `.gitignore` for `*.db` and build artifacts.
- Initialize Go module; add `modernc.org/sqlite` dependency.
- **Checkpoint:** `go build ./...` succeeds with a stub `main.go`; `git status` clean and committed. Report to user. **Wait for go-ahead** before P2b.

### P2b — Foundation: OpenAPI contract
- Create `proto/phone_book.yaml` (OpenAPI 3.1 — source of truth, D12): the 5 CRUD endpoints + `GET /` (UI) + `GET /healthz`; Entry shape per Q4; JSON error envelopes.
- **Checkpoint:** contract validates against OpenAPI 3.1 schema; committed. Report to user. **Wait for go-ahead** before P3a.

### P3a — Core: SQLite store layer
- Implement `go/store/`: schema, migration on startup, WAL mode, single connection (D5), CRUD methods (List/Get/Create/Update/Delete).
- **Checkpoint:** `go test ./store/` passes for store unit tests (in-memory or temp-file SQLite, cleaned up on teardown). Report to user. **Wait for go-ahead** before P3b.

### P3b — Core: HTTP handlers + server-side rendered UI
- Implement `go/handlers/`: 5 CRUD endpoints per contract using `net/http`+`ServeMux` (D15); JSON encode/decode; error envelopes.
- Implement `go/ui/`: server-side render the entry list with add/edit/delete forms from Go structs with JSON tags (D7); minimal separate CSS file.
- Wire `main.go`: routes `/` (UI), `/entries` + `/entries/{id}` (API), `/healthz`.
- **Checkpoint:** `go test ./...` passes for handler unit tests (API-only, D8); start the binary on the workspace and `curl` a full create/read/update/delete cycle against `localhost`. Report to user. **Wait for go-ahead** before P4a.

### P4a — Safety & failure handling (§8, §14)
- Input validation (non-empty name/phone_number, valid UUID path param); error envelopes for all non-2xx; HTTP server timeouts (read/write/idle); idempotency of DELETE/PUT by id.
- Fail-fast on missing DB file or failed migration; no silent fallbacks (D9).
- **Checkpoint:** failure-injection API tests (bad input, missing DB, malformed UUID) produce explicit error envelopes, not silent successes. Report to user. **Wait for go-ahead** before P5a.

### P5a — Observability & ops (§15)
- `/healthz` returns 200 with DB-connected status; structured JSON logs to stdout; basic request/error counters.
- Write `k8s/` manifests: Namespace, Deployment, Service, PVC for SQLite, liveness/readiness probes, resource requests.
- **Checkpoint:** `/healthz` returns 200; logs are structured JSON; `kubectl apply --dry-run=client -f k8s/` validates manifests. Report to user. **Wait for go-ahead** before P6a.

### P6a — Workspace-local integration validation (no KIND per D13)
- Integration test (API-only, D8): start the backend binary on workspace-5080, exercise the full add/edit/delete flow via HTTP; assert data persists across a process restart (SQLite file on disk).
- Top-level `go test ./...` suite including integration tests; teardown of test DB on completion.
- **Checkpoint:** full test suite passes on workspace-5080; restart the process and confirm previously created entries persist. Report to user. **Wait for go-ahead (and kubeconfig)** before P6b.

### P6b — Deploy to user cluster (requires kubeconfig from user)
- **Prerequisite:** user provides kubeconfig for the target cluster.
- Build the container image; push to the cluster's image registry (registry details confirmed from kubeconfig/cluster at this point).
- `kubectl apply -f k8s/` using the user-provided kubeconfig; verify pods become healthy and Service is reachable.
- **Checkpoint:** `kubectl get pods` shows Running+Ready; `kubectl get svc` shows the Service; a remote `curl` to the Service hits `/healthz` and `/entries`. Report to user. **Wait for go-ahead** before P6c.

### P6c — Post-deploy validation & rollback drill
- Against the deployed service: exercise the full add/edit/delete flow via the Service URL; assert persistence across a pod restart (PVC-backed SQLite).
- Rollback drill: `kubectl rollout undo` the Deployment; verify the previous revision comes back healthy; confirm PVC data survives.
- **Checkpoint:** deployed CRUD flow works end-to-end; rollback drill succeeds with data intact. Report to user. **Done.**

## Validation Strategy (guide-lines.md §17; D8/D13 — API-only, workspace-local, no KIND)

- **Static:** `go vet` + `gofmt` check; validate `proto/phone_book.yaml` against OpenAPI 3.1; `kubectl apply --dry-run=client -f k8s/`.
- **Unit (API-only, D8):** Go handler tests (per endpoint) using `net/http/httptest`; SQLite migration/store tests.
- **Integration (workspace-local):** start the backend binary on workspace-5080; exercise the full add/edit/delete flow end-to-end via HTTP (`curl`/`httptest`); assert data persists across a process restart.
- **Failure:** invalid payloads, duplicate ids, missing DB → explicit error envelopes, no silent fallbacks.
- **Deployment validation:** `kubectl` against user-provided kubeconfig — pods Ready, `/healthz` responds, Service has an endpoint.

## Rollout / Rollback (guide-lines.md §18)

- **Rollout (workspace-local dev):** `go build` → run binary on workspace serving a local port.
- **Rollout (K8s deploy):** build container image → push to registry → `kubectl apply -f k8s/` using user-provided kubeconfig → verify probes → Service reachable.
- **Rollback (K8s):** `kubectl rollout undo deployment/phone-book` (or re-apply prior manifest revision); SQLite file on PVC is preserved (additive migrations only; no destructive schema changes without backup).
- **Data safety:** SQLite file lives on a PVC in K8s / on the workspace filesystem locally; backup before any migration; rollback never deletes the DB file unless explicitly confirmed.

## Risks (guide-lines.md §1)

- **R1 — Language gate:** ✅ Resolved (D3). Go + server-side rendered UI approved.
- **R2 — SQLite write contention:** Demo app, single connection (D5), WAL mode — low risk.
- **R3 — Contract drift:** Backend diverges from `proto/`. *Mitigation:* handlers conform to OpenAPI; spec is the reference (D12).
- **R4 — Pure-Go SQLite performance:** `modernc.org/sqlite` is slower than CGo `mattn/go-sqlite3` but avoids the C toolchain dependency entirely. *Accepted* for a demo app (D4).
- **R5 — Kubeconfig target unknown:** Until the user provides the kubeconfig, the deployment cluster/context is unverified. *Mitigation:* user supplies kubeconfig at P6; verify context + connectivity before any `apply` (per kubectl safety rules).
- **R6 — Container image registry:** `k8s/` Deployment needs an image to pull; registry/push access is not yet confirmed. *Mitigation:* resolve registry target in the backend component plan (P1) or at P6.

## Current Checkpoint (guide-lines.md §1)

- **Status:** Grand plan restructured into checkpoint-gated phases (D16). All Open Questions (Q1–Q6) resolved. Language gate (§6) cleared. Toolchain verified. HTTP server decision recorded (D15: `net/http` + `ServeMux`).
- **Gates cleared:**
  1. ✅ User approved the plan direction and answered Q1–Q6.
  2. ✅ Language gate (Q1) cleared — Go backend, server-side rendered UI from Go structs.
  3. ✅ Toolchain present (Go 1.26.5, kubectl 1.36.2).
  4. ✅ Phases restructured into checkpoint-gated sub-phases (P1 → P6c), each ending with verify → report → wait for go-ahead.
- **Phase protocol (D16):** every phase ends with a checkpoint: verify → report to user → wait for explicit go-ahead before the next phase. No auto-advance.
- **Remaining gate before code:** P1 component plan must be written and approved (guide-lines.md §4).
- **Awaiting from user:** kubeconfig for the deployment target cluster (needed at P6b, not before).
- **Next action:** on user go-ahead, proceed to P1 — write `plans/phone-book-backend-implementation-plan.md`.

---

*This plan follows `plans/guide-lines.md`. All open questions are resolved and the §6 language gate is cleared. Execution is checkpoint-gated (D16): each phase reports and waits for explicit go-ahead before the next.*
