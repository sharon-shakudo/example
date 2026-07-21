# Phone Book Backend — Component Implementation Plan

> Component plan for the Phone Book Service backend.
> Grand plan: `plans/phone-book-service-implementation-plan.md`. Guidelines: `plans/guide-lines.md` (§4).
> Phase: **P1 — Component Plan**. Status: **Awaiting approval** (§4 approval gate; D16 checkpoint).
> No code, manifests, scripts, or deployment artifacts are written for this component until this plan is approved.

## 1. Component / Service Name

**Phone Book Backend** — a single Go service exposing a REST API over SQLite (pure-Go `modernc.org/sqlite`) and a server-side rendered HTML UI from Go structs with JSON tags.

There is **no separate frontend component plan**: per D7 the UI is rendered server-side by this backend, so the frontend scope is absorbed here (grand plan P1 resolves the grand-plan "Required Implementation Areas" listing of a separate frontend plan in favor of a single absorbed backend plan).

## 2. Implementation Location (guide-lines.md §2)

- **Repository:** `github.com/sharon-shakudo/example`
- **Root directory:** `/workspace/example` on workspace-5080 (`0723fe77`)
- **Base branch:** `main` (feature work on `NNN-phone-book-*` branches per D11)
- **Component plan (this file):** `plans/phone-book-backend-implementation-plan.md`
- **Toolchain (verified — A2/D14):** Go 1.26.5 (`/shakudo/bin/go`), kubectl 1.36.2, Ubuntu 24.04 x86_64.

## 3. Goal

Deliver the backend service for the Phone Book: CRUD REST endpoints over a single `phone_book_entries` SQLite table, a server-side rendered list/add/edit/delete UI, a `/healthz` endpoint, JSON error envelopes, and Kubernetes manifests for deployment via a user-provided kubeconfig.

## 4. Scope

- Go `net/http` + stdlib `http.ServeMux` (Go 1.22+ method+path patterns) HTTP server (D15). No web framework.
- 5 CRUD endpoints + `GET /` (SSR UI) + `GET /healthz`.
- Pure-Go `modernc.org/sqlite` persistence: schema, startup migration, WAL mode, single connection, no pool (D4, D5).
- Server-side rendered HTML UI from Go structs annotated with JSON tags (D7); minimal separate CSS file; no inline JS/CSS (D10).
- JSON error envelopes for all non-2xx (D9, §14).
- Workspace-local API-only test plan: `go test` + `net/http/httptest` + `curl` (D8, D13). No KIND, no browser tests.
- `k8s/` manifests: Namespace, Deployment, Service, PVC for SQLite, liveness/readiness probes (D13).
- Container build artifacts (`Dockerfile`, `build.sh`) for P6b deployment.

## 5. Non-Goals

- Auth/authz/multi-tenancy (grand plan Non-Goals).
- Search/filter/pagination beyond a simple list.
- Connection pooling / HA clustering of SQLite (D5).
- `go:embed` of assets (D6); client-side JS framework / SPA / TypeScript (D7).
- Browser/UI automated tests (D8).
- KIND testbed (D13).
- Codegen from OpenAPI (D12 — OpenAPI is the reference spec the code matches; codegen optional).
- Separate frontend component plan (absorbed here per D7/P1).

## 6. Assumptions

- **A1:** repo/branch/root established (`github.com/sharon-shakudo/example`, `main`, `/workspace/example`).
- **A2:** toolchain present (Go 1.26.5, kubectl 1.36.2). Verified.
- **A3:** SQLite is the sole persistence (embedded, file-backed).
- **A4:** single writer (the backend process) accesses the SQLite file.
- **A5:** user provides kubeconfig for the deployment target (P6b prerequisite).
- **A6:** pure-Go `modernc.org/sqlite` — no C compiler required.

## 7. Plan-Derived Directory Layout (guide-lines.md §2, §3, §9)

```text
/workspace/example/
├── plans/
│   ├── guide-lines.md                              # existing
│   ├── phone-book-service-implementation-plan.md   # grand plan (existing)
│   └── phone-book-backend-implementation-plan.md   # THIS file (P1)
├── proto/
│   └── phone_book.yaml                             # OpenAPI 3.1 contract (P2b)
├── go/
│   ├── go.mod                                      # module github.com/sharon-shakudo/example (P2a)
│   ├── main.go                                     # entrypoint: wiring, routes, server (P3b)
│   ├── handlers/                                   # HTTP handlers per endpoint (P3b, P4a)
│   ├── store/                                      # SQLite layer: schema, migration, CRUD (P3a)
│   ├── ui/                                         # server-side rendered views from Go structs (P3b)
│   └── static/                                     # CSS only, served directly (P3b)
├── k8s/                                            # deployment manifests (P5a)
│   ├── namespace.yaml
│   ├── deployment.yaml
│   ├── service.yaml
│   └── sqlite-pvc.yaml
├── common/                                         # shared abstractions (§9) (P2a)
│   └── README.md
├── Dockerfile                                      # container build (P6b)
└── build.sh                                        # image build helper (P6b)
```

**File rules (§3, D10):** every source file ≤ 500 lines; one package per logical concern; no inline JS/CSS in HTML; CSS in a separate `.css` file under `go/static/`.

**Abstraction (§9):** shared helpers (error envelopes, JSON encode/decode, validation, logging) live under `common/` and are imported by `go/handlers`, `go/store`, `go/ui`. No speculative abstractions — only factor code into `common/` once reused in two or more places.

## 8. Interfaces, APIs, Routes, Contracts (D12, §14)

API contract source of truth: `proto/phone_book.yaml` (OpenAPI 3.1), created in P2b. Provisional shape (from grand plan):

| Method | Path | Body | Response |
|---|---|---|---|
| GET | `/entries` | — | 200 array of Entry |
| POST | `/entries` | `{name, phone_number}` | 201 Entry |
| GET | `/entries/{id}` | — | 200 Entry |
| PUT | `/entries/{id}` | `{name, phone_number}` | 200 Entry |
| DELETE | `/entries/{id}` | — | 204 |
| GET | `/` | — | 200 text/html (SSR UI) |
| GET | `/healthz` | — | 200 |

**Entry:** `{ "id": "uuid", "name": "string", "phone_number": "string", "created_at": "iso8601", "updated_at": "iso8601" }`

**Error envelope (all non-2xx, §14/D9):** `{ "error": { "code": "string", "message": "string" } }` — no HTML error pages.

**Routing (D15):** `http.ServeMux` Go 1.22+ method+path patterns, e.g. `mux.HandleFunc("GET /entries/{id}", h.GetEntry)`; path params via `r.PathValue("id")`.

## 9. Contract Artifacts under proto/ (§2, D12)

- `proto/phone_book.yaml` — OpenAPI 3.1 spec (created P2b): the 5 CRUD endpoints + `GET /` + `GET /healthz`; Entry schema; JSON error envelope schema. This is the reference spec the Go handlers conform to. Not protobuf — D12 resolved OpenAPI 3.1 as the contract format for this demo service.

## 10. Kubernetes Manifests under k8s/ (§15, D13, P5a)

- `namespace.yaml` — dedicated namespace.
- `sqlite-pvc.yaml` — PersistentVolumeClaim for the SQLite file (durable across pod restarts; `Retain` reclaim policy).
- `deployment.yaml` — Deployment: container image, env (DB path, listen addr), volume mount for PVC, liveness probe → `/healthz`, readiness probe → `/healthz`, resource requests.
- `service.yaml` — Service exposing the HTTP port.

Manifests are production-compatible and applied via user-provided kubeconfig in P6b. No KIND (D13).

## 11. Build Artifacts (§2, P6b)

- `Dockerfile` (repo root) — multi-stage: build Go binary from `go/`, copy into a minimal runtime image. No CGo (D4).
- `build.sh` (repo root) — builds and tags the container image for the target registry (registry confirmed from kubeconfig at P6b).

## 12. Dependencies (§14)

- **External Go dependency (only one planned):** `modernc.org/sqlite` (pure-Go SQLite, D4). All other HTTP/JSON needs served by the Go standard library (`net/http`, `encoding/json`).
- **UUID generation:** prefer stdlib (`crypto/rand`) to keep dependencies minimal; if `github.com/google/uuid` is added during P3a, it will be noted at that checkpoint.
- **Runtime dependencies:** none beyond the binary + a writable filesystem path for SQLite.
- **Deployment dependencies:** a container registry reachable from the target cluster (P6b) and a user-provided kubeconfig (A5).
- No service-to-service dependencies (single service).

## 13. Implementation Phases (§12 — phased, checkpoint-gated per D16)

This component is implemented across the grand plan's phases P2a → P6c. Each phase ends with **verify → report → wait for go-ahead**.

- **P2a — Foundation: repo skeleton + Go module.** Create `proto/`, `go/` (+`go.mod`), `go/handlers/`, `go/store/`, `go/ui/`, `go/static/`, `k8s/`, `common/`; `.gitignore` (`*.db`, build artifacts); init module; add `modernc.org/sqlite`. *Verify:* `go build ./...` succeeds with stub `main.go`; `git status` clean & committed.
- **P2b — Foundation: OpenAPI contract.** Create `proto/phone_book.yaml` (OpenAPI 3.1). *Verify:* validates against OpenAPI 3.1; committed.
- **P3a — Core: SQLite store layer.** `go/store/`: schema, startup migration, WAL, single connection, CRUD (List/Get/Create/Update/Delete). *Verify:* `go test ./store/` passes (temp-file SQLite, teardown cleanup).
- **P3b — Core: HTTP handlers + SSR UI.** `go/handlers/`: 5 CRUD endpoints via `net/http`+`ServeMux`; JSON encode/decode; error envelopes. `go/ui/`: SSR list/add/edit/delete from Go structs + JSON tags; separate CSS. `main.go`: wire routes `/`, `/entries`, `/entries/{id}`, `/healthz`. *Verify:* `go test ./...` passes (handler unit tests, API-only D8); start binary on workspace and `curl` a full CRUD cycle against localhost.
- **P4a — Safety & failure handling (§8, §14).** Input validation (non-empty name/phone_number, valid UUID path param); error envelopes for all non-2xx; server timeouts (read/write/idle); idempotency of DELETE/PUT by id; fail-fast on missing DB / failed migration (D9, no silent fallbacks). *Verify:* failure-injection API tests (bad input, missing DB, malformed UUID) yield explicit error envelopes, not silent successes.
- **P5a — Observability & ops (§15).** `/healthz` returns 200 with DB-connected status; structured JSON logs to stdout; basic request/error counters. Write `k8s/` manifests (Namespace, Deployment, Service, PVC, probes, resources). *Verify:* `/healthz` 200; logs structured JSON; `kubectl apply --dry-run=client -f k8s/` validates.
- **P6a — Workspace-local integration validation (no KIND, D13/D8).** Integration test: start backend binary on workspace-5080, exercise full add/edit/delete via HTTP; assert persistence across process restart (SQLite file on disk). Top-level `go test ./...` incl. integration tests; teardown test DB. *Verify:* suite passes on workspace-5080; restart process; entries persist.
- **P6b — Deploy to user cluster (requires kubeconfig, A5).** Build + push image; `kubectl apply -f k8s/` via user kubeconfig; verify pods Running+Ready, Service reachable. *Verify:* `kubectl get pods` Running+Ready; `kubectl get svc`; remote `curl` to Service hits `/healthz` and `/entries`.
- **P6c — Post-deploy validation & rollback drill.** Exercise CRUD via Service URL; assert persistence across pod restart (PVC-backed). Rollback drill: `kubectl rollout undo`; verify previous revision healthy; PVC data survives. *Verify:* deployed CRUD end-to-end; rollback succeeds with data intact.

## 14. Validation and Tests (§17; D8/D13)

- **Static (§17.1):** `go vet ./...`; `go build ./...`; OpenAPI 3.1 validation of `proto/phone_book.yaml`; `kubectl apply --dry-run=client -f k8s/`.
- **Unit (§17.2):** `go test ./store/` (CRUD, migration, WAL, single-conn); `go test ./handlers/` (request decode, error envelopes, routing) via `net/http/httptest`.
- **Integration (§17.3):** `go test ./...` end-to-end against a real temp-file SQLite; full CRUD cycle via HTTP; persistence across process restart.
- **Failure-mode (§17.4):** bad input, malformed UUID, missing DB, failed migration → explicit error envelopes (D9).
- **Operational (§17.5):** `/healthz` reflects DB status; structured JSON logs; counters.
- **Rollout (§17.6):** post-deploy smoke test (`/healthz`, `/entries`); rollback drill (P6c).
- **No browser/UI tests (D8); no KIND (D13).**

## 15. Rollout / Rollback (§18)

- **Rollout:** build image (P6b) → push to registry → `kubectl apply -f k8s/` → wait pods Ready → smoke test `/healthz` + `/entries`.
- **Rollback:** `kubectl rollout undo deployment/<name>`; previous revision returns; PVC-backed SQLite data survives pod replacement. Manifests are versioned in git (GitOps-friendly, §15).

## 16. Risks, Assumptions, Open Questions (§1, §22)

- **Risks:**
  - R1: SQLite single-writer contention under concurrent writes — mitigated by D5 (demo app, single connection, low concurrency expected).
  - R2: PVC data loss if reclaim policy misconfigured — mitigated by `Retain` policy in `sqlite-pvc.yaml` and the P6c persistence drill.
  - R3: Pure-Go `modernc.org/sqlite` behavioral differences from CGo SQLite — mitigated by P3a/P6a tests against a real temp-file DB.
  - R4: Source-file growth — mitigated by the D10 500-line limit and logical package splits.
- **Assumptions:** A1–A6 (§6).
- **Open Questions:** none for this component. (Grand plan Q1–Q6 all resolved.) Any new question arising during implementation is raised at the phase checkpoint per D16.

## 17. Current Checkpoint (§1, D16)

- **Phase:** P1 — Component Plan.
- **Deliverable:** this file, `plans/phone-book-backend-implementation-plan.md`, committed on branch `001-phone-book-p1`.
- **Status:** Awaiting user approval (§4 approval gate). No code/manifests/scripts/deployment artifacts are written for this component until approved.
- **Next (after explicit go-ahead):** P2a — repo skeleton + Go module.
