Warning: Permanently added '[2.tcp.us-cal-1.ngrok.io]:25709' (ED25519) to the list of known hosts.
# Implementation Guidelines for Executing Future Plans

## Purpose

This document is a reusable guide for turning architecture, strategy, or platform plans into executable implementation work. It is intended to be used before implementation begins, especially for plans that mix infrastructure, configuration, SDK/library code, application integration, distributed-system behavior, testing, and operations.

The core principle is simple:

> The chat is for exploration. The document is the durable source of truth.

When a discussion is long, nuanced, or subject to context compaction, all important decisions must be captured here or in the plan's own source-of-truth files before implementation proceeds.

---

## 1. Source-of-Truth Discipline

Before implementing any plan, establish a durable source of truth.

### Required artifacts

For a substantial plan, create or identify:

- A canonical plan document.
- An implementation guide or execution checklist.
- A decision log.
- An open-questions list.
- A validation checklist.
- A rollout and rollback section.
- If execution is long-running, an explicit state file or progress tracker.

### Rule

Do not rely on chat history as the implementation source of truth. Chat may contain brainstorming, discarded ideas, corrections, and ambiguity. The document must contain the distilled decisions.

### Remote Mac shell rule

- When remote working on Mac, always use/run `/bin/bash` when you are on zsh. This will put all tools in the default path so you can use them.
- When implementing on Mac, never use the `jhub_bash` tool or the `jhub_session`. Use the Mac-local execution path instead.
- When implementing on Mac, if a required tool is missing, stop immediately and alert the user. Do not switch environments or silently work around the missing tool without explicit approval.
- When checking tools over SSH or another non-interactive Mac `/bin/bash` session, first account for common Mac tool paths that may be absent from the inherited PATH. Export or check `/usr/local/bin` and `/opt/homebrew/bin` before declaring a tool missing; for example, verify `/usr/local/bin/kubectl` directly if `command -v kubectl` fails.

### Recommended structure

```md
# Plan Execution Source of Truth

## Goal
## Scope
## Non-Goals
## Assumptions
## Implementation Location: Repository, Branch, Root Directory
## Plan-Derived Directory Layout
## Required Implementation Areas
## Decisions
## Open Questions
## Phases
## Validation
## Rollout / Rollback
## Risks
## Current Checkpoint
```

---

## 2. Guideline #1: Establish Repository, Branch, and Root Directory

Before implementing any plan, the implementation location must be explicit.

### Required location context

If any of the following are missing from the plan, stop and ask for them before implementation begins:

- Repository.
- Target branch.
- Root directory.

Do not infer these values unless the user explicitly authorizes the inference.

### Important correction

Do **not** ask the user to define required subdirectories or service directories as part of missing location context. Those directories are driven by the plan itself.

The plan determines:

- Which services/components exist.
- Which services need their own service directories.
- Which protocol contracts are required.
- Which Kubernetes manifests are required.
- Which languages are present, such as Go or Rust.

If the plan is ambiguous about the services or components, ask a clarification about the plan's intended components or behavior, not about directory names.

### Standard implementation directory layout

When implementation artifacts are required, derive the directory layout from the plan using this convention:

```text
<root-directory>/
  proto/
    # All Protocol Buffer files.
    # Examples: .proto files for models, service contracts, messages, and APIs.

  k8s/
    # Kubernetes manifests for deploying this service/system.

  <service-name>/
    Dockerfile
    build.sh
    # One subdirectory per service described by the plan.

  go/
    # All Go code, only if the plan contains Go components.

  rust/
    # All Rust code, only if the plan contains Rust components.
```

### Rules

- `proto/` contains all protocol buffers.
- Every `.proto` file must be created under the relevant `proto/` directory.
- Over-the-wire models exchanged between services must use protocol buffer binary encoding unless the user explicitly approves not using protocol buffers.
- Every `.proto` file must follow the `//kaji -` instructions documented in the example `scantool.proto` file in that same `proto/` directory.
- Protocol buffer bindings must be generated only by updating and using the `make-bindings.sh` script in the same `proto/` directory.
- Run `make-bindings.sh` from the proto directory where it resides. From the repository root, use:

  ```bash
  cd <component-root>/proto
  /bin/bash make-bindings.sh
  ```

  Do not invoke it from a parent directory.
- Do not generate Go or Rust protocol buffer bindings manually. If binding generation has an issue, stop and report it to the user.
- `k8s/` contains Kubernetes manifests.
- Each service described by the plan gets its own service subdirectory.
- Each service subdirectory contains a `Dockerfile` and `build.sh`, unless the user explicitly approves another build convention.
- `go/` is created only when the plan contains Go components, and all Go code goes there.
- `rust/` is created only when the plan contains Rust components, and all Rust code goes there.
- Required subdirectories and service directories are derived from the plan; they are not separate missing-context questions for the user.

### Rule

No implementation starts until repository, target branch, and root directory are known. After that, the implementation directory structure is derived from the plan.

---

## 3. Guide #2: Organize Source Files into Logical Packages and Keep File Types Separate

Source code must be organized for long-term maintainability before implementation begins. A plan should not be executed by creating large mixed-purpose files or by embedding one source type inside another.

### Logical package/module rule

Source files must be divided into logical packages, modules, or components. The structure should follow the responsibilities described by the plan.

Examples of logical divisions include:

- Models and data contracts.
- API or request handlers.
- Messaging clients and publishers/subscribers.
- Workflow or transaction coordination.
- Service-specific business logic.
- Configuration loading.
- Validation and error handling.
- Tests and test helpers.

### 500-line source file limit

No source file should ever exceed **500 lines of code**.

This limit applies to, at minimum:

- Rust source files.
- Go source files.
- JavaScript source files.
- HTML source files.
- CSS source files.

If a file approaches the limit, split it into smaller logical files before continuing implementation. Do not wait until the file becomes difficult to review or maintain.

### Separate file-type rule

Each source type must live in its own file type. Do not embed one source language or source type inside another.

Rules:

- JavaScript belongs in `.js` or appropriate JavaScript/TypeScript source files, not inline inside HTML.
- CSS belongs in `.css` or appropriate stylesheet files, not inline inside HTML.
- HTML belongs in HTML/template files, not inside JavaScript strings unless the framework explicitly requires a template convention approved for the project.
- Go code belongs in `.go` files.
- Rust code belongs in `.rs` files.
- Generated files should be separated from hand-written source files when practical.

### Anti-patterns

Avoid:

- A single large file containing models, handlers, clients, and utilities together.
- Inline JavaScript in HTML.
- Inline CSS in HTML.
- HTML templates embedded as large JavaScript strings.
- Mixing generated code with hand-written code in the same editable file.
- Allowing a file to exceed 500 lines and promising to refactor later.

### Rule

Implementation must keep source files organized by logical responsibility, keep every source file at or below 500 lines of code, and keep Rust, Go, JavaScript, HTML, and CSS in separate files instead of embedding one type inside another.

---

## 4. Guide #3: Grand Plans Require Approved Component Implementation Plans

A grand plan is a plan that contains multiple services, components, subsystems, languages, deployment units, or operational workstreams. Grand plans must not be implemented directly from the high-level plan alone.

### Rule

When a grand plan contains multiple services or components, create a detailed implementation plan for the relevant component or service before implementation begins.

That detailed plan must be written under the main root directory's `plans/` directory:

```text
<main-root-directory>/
  plans/
    <component-or-service>-implementation-plan.md
```

Implementation may continue **only after the detailed component/service implementation plan is approved**.

### Required flow

```text
Grand plan
  -> identify services/components/workstreams
  -> choose the component/service to implement
  -> create detailed implementation plan under <main-root-directory>/plans/
  -> request approval
  -> wait for approval
  -> implement only the approved scope
```

### Detailed component/service implementation plan contents

The detailed plan should include:

- Component or service name.
- Scope and non-goals.
- Files and directories to create or modify.
- Protocol buffers required under `proto/`.
- Kubernetes manifests required under `k8s/`.
- Service directory and build artifacts, including `Dockerfile` and `build.sh`.
- Language-specific code locations, such as `go/` or `rust/`, when applicable.
- Interfaces, APIs, subjects, routes, or contracts exposed by the component.
- Dependencies on other services or components.
- Implementation phases.
- Validation and tests.
- Rollout and rollback steps.
- Risks, assumptions, and open questions.

### Approval gate

Approval of the grand plan does not automatically approve implementation of every component. For each component/service implementation plan, stop and wait for explicit approval before writing code, manifests, scripts, or deployment artifacts for that component.

### Rule

Grand-plan implementation must proceed through approved detailed plans under `<main-root-directory>/plans/`, one component/service scope at a time.

---

## 5. Guide #4: Integration Tests Must Use a KIND Testbed

- Any Kubernetes service developed under an implementation plan must include KIND integration tests as part of that implementation phase. The detailed plan must describe how those KIND tests are run and validated before the Kubernetes service is considered complete.

- Each service that should be deployed on Kubernetes MUST have a KIND test that validates its deployed functionality. The test must deploy the actual Kubernetes workload into KIND and validate the service behavior through its Kubernetes-facing API, webhook, controller loop, or service endpoint. Unit tests, simulations, or tests that only verify kubeconfig access do not satisfy this requirement.

Integration tests for implementation plans should run against a local Kubernetes-in-Docker testbed using the KIND framework. Do not use a shared or production cluster as the default integration-test target.

### Required KIND topology

The KIND testbed must include:

- 3 control-plane nodes.
- 3 worker nodes.

This topology is required so integration tests exercise multi-node Kubernetes behavior instead of only a single-node happy path.

### Required directory

The KIND setup must live under the main root directory in `kind/`:

```text
<main-root-directory>/
  kind/
    kind-config.yaml
    start.sh
    stop.sh
```

### Required files

The `kind/` directory should include:

- `kind-config.yaml` defining the 3-control-plane / 3-worker topology.
- `start.sh` to install `kind` if it is not available, then create/start the KIND testbed. If `kind` installation fails or a required installer prerequisite is missing, stop and alert the user.
- `stop.sh` to stop/delete the KIND testbed.
- Any supporting scripts needed to load images, install prerequisites, or prepare test namespaces.

### Integration-test rule

When a plan requires integration tests, the detailed implementation plan must explain:

- How the KIND testbed is started.
- How images are built and loaded into KIND.
- How Kubernetes manifests are applied to KIND.
- How tests are executed against KIND.
- How each KIND test scenario is registered in a top-level all-tests suite that can be run on request and validates all functionality.
- How results are collected.
- How the KIND testbed is stopped or cleaned up after test execution.
- How teardown is enforced even when tests fail, time out, or exit early, unless the user explicitly approves preserving the cluster for debugging.

### Execution-path rule

When an approved component plan specifies raw Kubernetes manifests for a KIND testing environment, execute that plan directly against the KIND testbed. Do not infer Flux, GitOps, HelmRelease, Helm chart, Kustomization-controller, ArgoCD, or production deployment paths from surrounding repository conventions.

Repository conventions can be used as background context, but they must not override the plan's explicit execution path. Raw-manifest KIND plans should keep artifacts in the plan-derived directories, such as `<main-root-directory>/k8s/` and `<main-root-directory>/kind/`, and apply those manifests only to the approved KIND kubeconfig/context.

If the execution path is ambiguous, pause and ask for clarification before creating GitOps, Flux, chart, or production deployment artifacts.

### No KIND flavoring

The Kubernetes manifests and images deployed to the KIND testbed must be **production-compatible** — the same manifests and images that run in KIND must run unchanged in production. Never create KIND-specific variants, overlays, patches, or shortcuts.

Prohibited KIND flavoring patterns:
- `NodePort` instead of `LoadBalancer` just because the target is KIND
- `hostPath` mounts instead of PersistentVolumes
- KIND-only image pull policy changes (e.g. `Always` → `Never`)
- KIND-specific resource limits or requests
- Separate `k8s/kind/` manifest directories alongside `k8s/`
- Environment variable overrides that only exist for KIND
- KIND-dedicated Dockerfiles or image tags

The **only** KIND-specific artifact is `kind/kind-config.yaml` (cluster topology). Everything else — manifests, images, configs — must be production-compatible and applied as-is.

If a manifest does not work in KIND without modification, the manifest is wrong. Fix the manifest; do not create a KIND variant.

### Rule

Integration testing must use a KIND testbed under `<main-root-directory>/kind/` with 3 control-plane nodes, 3 worker nodes, and start/stop scripts. Every KIND test scenario must also be added to a top-level all-tests suite that can be run on request and validates all functionality. After KIND test execution, the cluster must be torn down and cleaned using the approved `stop.sh` or equivalent cleanup path, including on failure, timeout, or early exit unless the user explicitly approves preserving the cluster for debugging. When the approved plan says raw manifests should be applied to KIND, implement and validate that raw-manifest KIND path only; do not substitute a GitOps, Flux, chart, or production deployment path without explicit approval. All manifests and images deployed to KIND must be production-compatible — no KIND-specific variants, overlays, patches, or shortcuts. The only KIND-specific artifact is `kind/kind-config.yaml`.

---

## 6. Guideline #5: Code Implementation Requires Target-Language Approval

When an approved plan contains any code implementation, plan approval alone is not enough to begin coding. The target programming language or languages must also be explicitly approved by the user.

### Rule

If a plan contains any code implementation, stop after plan approval and request a second approval for the target language or languages before writing code.

This applies even when the plan appears to imply a language. Do not infer or proceed with a target language unless the user explicitly approves it.

### Required flow

```text
Plan contains code implementation
  -> user approves the plan
  -> identify proposed target programming language(s)
  -> ask user to approve the language(s)
  -> wait for explicit language approval
  -> begin code implementation only after approval
```

### Approval request examples

Use explicit language-approval prompts such as:

```text
The approved plan requires code implementation. I intend to implement this component in Go. Please approve Go as the target language before I continue.
```

```text
The approved plan appears to require both Go and Rust components. Please approve Go and Rust as the target languages before I begin implementation.
```

### Rule

No code implementation begins until both the plan and the target programming language(s) are approved.

---

## 7. Guideline #6: SDKs and Reusable Components Must Be Interface-Based

SDKs and reusable components are contract surfaces. They must not expose only concrete implementations. They must define clear interfaces that consumers can depend on.

### Rule

Any SDK or reusable component must always be interface-based. Interface source code must be created under the implementation language directory in a separate package or directory named `ifs/`.

```text
<component-root>/
  <language>/
    ifs/
      # Language-specific interface source code and contracts for the SDK or reusable component

    <implementation-package>/
      # Concrete implementations of those interfaces
```

For example:

```text
<component-root>/<language>/ifs/
  # <Language> interface source code

<component-root>/<language>/sdk/
  # <Language> SDK implementation source code
```

### Interface-boundary requirements

- `<language>/ifs/` contains the language-specific public interface source code and contracts for the SDK or reusable component.
- Concrete implementations live outside `<language>/ifs/`.
- Consumers should depend on the interfaces/contracts from the language-specific `ifs/`, not directly on concrete implementations.
- Reusable behavior should be hidden behind interfaces so implementations can be replaced, mocked, tested, or evolved safely.
- SDK plans must identify which language-specific interfaces belong in `<language>/ifs/` before implementing concrete behavior.

### Anti-patterns

Avoid:

- Exposing only concrete structs/classes/functions from an SDK.
- Making consumers import concrete implementation packages when an interface should exist.
- Mixing interface source code and concrete implementation details in the same package when the component is meant to be reusable.
- Creating reusable components without a clear testable contract boundary.

### Rule

No SDK or reusable component implementation is complete until its interface source code exists in the implementation language-specific `<language>/ifs/` directory and consumers can depend on those interfaces rather than concrete implementations.

---

## 8. Guideline #7: No Fallbacks Without Explicit Double Confirmation

Fallbacks can hide real failures and create silent behavior that is hard to debug. Implementation should make failures visible, actionable, and debuggable instead of silently switching to another behavior.

### Rule

Never implement a fallback by default.

When something does not work, the system must alert, error, fail visibly, or stop safely. It must not silently switch to another path, backend, mode, API, configuration, build method, data source, or behavior.

### Default failure behavior

```text
Primary path fails
  -> report the failure clearly
  -> expose the error or alert
  -> stop or fail safely
  -> do not fallback silently
```

### Fallback approval gate

A fallback may be implemented only after explicit user approval with double confirmation.

The second confirmation must make the risk clear, for example:

```text
You are asking me to add a fallback from A to B.
Please confirm again that you approve this fallback behavior, knowing it may hide the primary failure path and make future debugging harder.
```

Only after that second confirmation may fallback behavior be implemented.

### Anti-patterns

Avoid:

- Falling back from one API/client/backend to another without making the primary failure visible.
- Falling back from one build method to another.
- Falling back from one data source to another.
- Falling back from one authentication or authorization path to another.
- Silently ignoring errors and continuing with degraded behavior.
- Implementing fallback behavior because it seems convenient or resilient without user-approved semantics.

### Rule

No fallback is allowed unless the user explicitly approves it with double confirmation. Otherwise, failures must be visible through errors, alerts, or safe stops.

---

## 9. Guideline #8: Abstract Reusable Code into `common/`

Duplicate code is bad practice and is hard to maintain. During implementation, always look for abstraction opportunities before copying logic across services, packages, components, or languages.

### Rule

When there is an opportunity for code abstraction, the reusable code must be placed in a shared package or directory named `common/`.

This applies to all coding languages, including but not limited to:

- Go.
- Rust.
- Python.
- JavaScript.
- TypeScript.
- HTML/CSS-related helpers where applicable.
- Any other language used by the implementation plan.

```text
<component-root>/
  common/
    # Shared abstractions, helpers, utilities, reusable logic

  <feature-or-service-a>/
    # Uses common abstractions

  <feature-or-service-b>/
    # Uses common abstractions
```

### Abstraction requirements

- Before duplicating logic, check whether a shared abstraction belongs in `common/`.
- Shared helpers, utilities, clients, validators, serializers, test helpers, constants, and reusable behavior should live in `common/`.
- Callers should use the shared abstraction instead of maintaining local copies.
- Abstractions should remain focused and practical; do not create speculative abstractions for behavior used only once.
- If similar logic appears in two or more places, treat it as an abstraction candidate.

### Anti-patterns

Avoid:

- Copying the same helper into multiple services.
- Duplicating validation, serialization, parsing, retry, or error-handling logic.
- Creating language-specific duplicate implementations when a shared package-level abstraction is possible within that language area.
- Leaving repeated code in place because it is faster in the short term.
- Creating overly broad abstractions that hide unrelated responsibilities.

### Rule

Implementation must actively look for abstraction opportunities. Duplicate code should be avoided, and reusable abstractions must be placed under `common/` across all implementation languages.

---

## 10. Classify What the Plan Actually Requires

Before coding, classify the work. Many plans sound like configuration work but actually require application or library implementation.

### Implementation categories

For each plan, explicitly mark whether it requires:

1. **Infrastructure implementation**
   - Kubernetes manifests
   - Helm charts or values
   - Terraform or cloud resources
   - Service accounts, RBAC, storage, ingress, networking

2. **Platform configuration**
   - NATS accounts, subjects, streams, consumers
   - Istio policy
   - Observability configuration
   - Runtime limits and quotas

3. **SDK or library code**
   - Reusable client wrappers
   - Routing abstractions
   - Retry, timeout, and error behavior
   - Leader election helpers
   - Transaction or workflow helpers

4. **Application integration code**
   - Service handlers
   - Publishers and subscribers
   - Request/reply endpoints
   - Idempotency handling
   - Local transaction boundaries

5. **Operational tooling**
   - Admin commands
   - Remediation scripts
   - Dashboards
   - Alerts
   - Runbooks

6. **Tests and validation code**
   - Unit tests
   - Integration tests
   - Failure-mode tests
   - Smoke tests
   - Load or soak tests where needed

### Rule

A plan is not ready to execute until these categories are explicitly identified.

---

## 11. Separate Planning from Execution

A plan describes intent. Implementation requires concrete artifacts.

Before implementation, convert the plan into:

- Files to create or modify.
- Interfaces to expose.
- Runtime behavior to guarantee.
- Failure behavior to handle.
- Tests that prove the behavior.
- Deployment and rollback steps.

### Implementation-readiness checklist

A plan is ready for implementation only when the following are clear:

- What problem is being solved?
- What is in scope?
- What is explicitly out of scope?
- What systems are touched?
- What repository is being changed?
- What target branch is being used?
- What root directory will contain the implementation?
- What service directories, protocol contracts, Kubernetes manifests, and language-specific directories are derived from the plan?
- Is this a grand plan with multiple services/components that requires a detailed component/service implementation plan under `plans/` before implementation?
- What code must be written?
- What reusable abstractions should be placed in `common/` to avoid duplicate code?
- If code must be written, which target programming language(s) require separate explicit user approval before coding?
- If the plan includes an SDK or reusable component, what interface source code must be defined under each implementation language-specific `<language>/ifs/` directory before concrete implementation?
- How will the source files be divided into logical packages/modules?
- How will the implementation keep every source file at or below 500 lines of code?
- How will Rust, Go, JavaScript, HTML, and CSS be kept in separate files without embedding one type inside another?
- What configuration must change?
- What data or state is affected?
- What failure modes matter?
- Does any proposed behavior include a fallback, and if so, has the user explicitly double-confirmed that fallback?
- What must be tested?
- If integration tests are required, how will the 3-control-plane / 3-worker KIND testbed under `kind/` be started, used, and stopped?
- How will success be measured?
- How will the change be rolled back?

If any of these are unclear, pause and clarify before implementation.

---

## 12. Use Phased Delivery

Avoid big-bang implementation. Deliver in phases that each produce a useful, verifiable result.

### Recommended phase model

1. **Discovery and inventory**
   - Inspect existing code, infrastructure, ownership, and constraints.
   - Identify authorship and prior decisions where relevant.

2. **Foundation**
   - Add the smallest safe base layer.
   - Example: deploy HA NATS and JetStream before building advanced SDK behavior.

3. **Core behavior**
   - Implement the primary user/system behavior.
   - Keep abstractions minimal and tied to actual requirements.

4. **Safety and failure handling**
   - Add retries, idempotency, fencing, dead letters, compensation, or rollback behavior as needed.

5. **Observability and operations**
   - Add metrics, traces, logs, dashboards, alerts, and runbooks.

6. **Validation and rollout**
   - Prove the behavior in tests and controlled deployment.

### Rule

Each phase must have an explicit verification step. If a phase cannot be verified, it is not a good implementation phase.

---

## 13. Simplicity and Scope Control

Implementation should be the smallest change that satisfies the plan.

### Guidelines

- Do not add speculative abstractions.
- Do not build for hypothetical future requirements unless the plan explicitly requires them.
- Prefer one well-governed shared system before introducing multiple clusters or duplicated infrastructure.
- Prefer clear conventions and validation over hidden magic.
- Avoid turning coordination systems into general-purpose databases.

### Anti-patterns

Avoid:

- Implementing every possible future extension immediately.
- Adding configuration switches without a current use case.
- Creating a framework when a small library is enough.
- Treating infrastructure deployment as equivalent to application integration.
- Claiming a distributed workflow is transactional without defining failure and compensation behavior.

---

## 14. Code Implementation Rules

When a plan requires code, code should be implemented deliberately and with clear boundaries.

### Required code-level practices

- Define stable interfaces before broad usage.
- Keep SDK or shared-library behavior reusable and well-tested.
- Make invalid configuration fail fast at startup.
- Use explicit error envelopes for distributed calls.
- Use timeouts on network calls.
- Use idempotency keys for retryable operations.
- Make side effects observable.
- Keep local transaction boundaries local.
- Avoid hidden global state unless explicitly justified.

### For SDK/client libraries

The SDK should own repeated patterns so applications do not hand-roll them inconsistently. Examples include:

- Request/reply behavior.
- Queue group subscription behavior.
- Retry and timeout policy.
- Error serialization.
- Subject naming helpers.
- Leader election behavior.
- Fencing tokens or epochs.
- Transaction/workflow helpers where required.
- Metrics and tracing hooks.

### Rule

If three or more services need the same distributed-system pattern, prefer an SDK/library primitive over repeated service-local implementations.

---

## 15. Infrastructure Implementation Rules

Infrastructure changes must be explicit, reviewable, and reversible.

### Required infrastructure practices

- Identify target environment before changing anything.
- Separate read-only inspection from mutation.
- Back up live resources before modification.
- Prefer GitOps or versioned configuration where available.
- Define resource ownership and lifecycle.
- Define storage, retention, and backup policies for durable state.
- Define health checks and readiness behavior.
- Define rollout and rollback commands.

### Rule

No production-impacting infrastructure mutation should happen without explicit approval, a backup or rollback path, and post-change validation.

---

## 16. Distributed-System Rules

Plans involving messaging, queues, transactions, workflows, locks, leader election, or retries must be treated as distributed-system plans.

### Required questions

- What happens if a message is delivered twice?
- What happens if a message is never delivered?
- What happens if a handler succeeds but the acknowledgement fails?
- What happens if the leader loses leadership mid-operation?
- What prevents stale leaders from continuing work?
- What state is durable?
- What state can be reconstructed?
- What requires manual remediation?
- What is the maximum acceptable delay?
- What is the maximum acceptable data loss, if any?

### Leader election

Leader election must include:

- Lease or ownership model.
- Renewal behavior.
- Leadership-loss callback.
- Fencing token or epoch.
- Shutdown/drain behavior.
- Partition behavior.
- Metrics and alerts.

### Workflow or saga transactions

Workflow-style transactions must include:

- Transaction ID.
- Idempotency key.
- Durable state machine.
- Ordered steps.
- Participant action handlers.
- Compensation handlers where possible.
- Retry and timeout policy.
- Audit trail.
- Dead-letter or stuck-state handling.
- Manual remediation path.

### Rule

Do not describe saga/workflow coordination as global ACID unless the system actually provides global ACID semantics.

---

## 17. Validation Strategy

Validation must be defined before implementation is considered complete.

### Validation layers

1. **Static validation**
   - Linting
   - Type checks
   - Schema checks
   - Config validation

2. **Unit tests**
   - SDK behavior
   - State transitions
   - Error handling
   - Idempotency logic

3. **Integration tests**
   - Real service interactions
   - Real messaging or storage dependency where appropriate
   - Startup validation

4. **Failure-mode tests**
   - Timeout
   - Retry
   - Duplicate delivery
   - Leader loss
   - Partial failure
   - Compensation failure

5. **Operational validation**
   - Metrics visible
   - Logs useful
   - Alerts configured
   - Runbook tested or reviewed

6. **Rollout validation**
   - Smoke test after deployment
   - Health checks pass
   - No unexpected error-rate increase
   - Rollback path confirmed

### Rule

Every implementation task should have a matching verification method.

---

## 18. Rollout and Rollback

Every non-trivial implementation needs a rollout plan.

### Rollout plan should include

- Target environment.
- Deployment mechanism.
- Order of operations.
- Expected temporary degraded states, if any.
- Smoke tests.
- Metrics to watch.
- Go/no-go criteria.
- Owner responsible for monitoring.

### Rollback plan should include

- Exact rollback commands or Git revert path.
- Data compatibility concerns.
- State cleanup requirements.
- Whether rollback is safe after partial execution.
- Manual remediation steps.

### Rule

If rollback is not straightforward, the plan must say so explicitly and define a remediation strategy.

---

## 19. Context Preservation During Long Discussions

For long design discussions, context must be preserved in durable form before compaction.

### Required practice

After each major topic, update the document with:

- The decision made.
- The reason for the decision.
- Alternatives rejected.
- Open questions.
- Any examples that clarify intent.

### Recommended checkpoint format

```md
## Context Checkpoint

Current goal:

Key decisions so far:

Open questions:

Implementation implications:

Next discussion topic:
```

### Rule

Compaction is safe only after important context has been converted into a durable summary or document section.

---

## 20. Decision Log Template

Required decision-log entry for fallback decisions:

```md
- Decision: Fallbacks are not allowed by default and require explicit double confirmation.
- Reason: Fallbacks can hide real failures and create silent behavior that is hard to debug.
- Applies to: Any implementation that would switch to an alternate path, backend, mode, API, configuration, build method, data source, or behavior after a failure.

- Decision: Reusable code abstractions must be placed in `common/`.
- Reason: Duplicate code is hard to maintain, test, and evolve safely.
- Applies to: All coding languages, including Go, Rust, Python, JavaScript, TypeScript, and any other implementation language.
```

Use this format for decisions that affect implementation:

```md
## Decision: <short title>

Status: Proposed | Accepted | Rejected | Superseded
Date:

### Decision

### Reason

### Alternatives considered

### Implementation implications

### Validation implications
```

---

## 21. Open Questions Template

Use this format to prevent unresolved issues from being lost:

```md
## Open Question: <short title>

### Question

### Why it matters

### Options

### Recommended default

### Blocking implementation?
Yes / No
```

---

## 22. Final Pre-Implementation Gate

Before implementation starts, confirm the following:

- The source-of-truth document is current.
- The scope and non-goals are clear.
- Required code and infrastructure changes are identified.
- Risks and failure modes are documented.
- Validation steps are defined.
- Rollout and rollback are defined.
- Open questions are either resolved or explicitly accepted as non-blocking.
- The implementation plan has been reviewed and approved.

### Rule

Do not start implementation just because the plan sounds directionally correct. Start only when the executable work is clear.

---

## 23. Working Principle

When executing future plans, use this guiding principle:

> Convert intent into explicit artifacts, explicit behavior, explicit validation, and explicit operational safety before writing production-impacting code or configuration.

A good implementation is not just code that exists. It is code, configuration, tests, observability, rollout, rollback, and documented decisions that together make the plan executable and operable.
