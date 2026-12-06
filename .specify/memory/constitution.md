<!--
SYNC IMPACT REPORT (temporary scratch material — remove before commit)
=====================================================================
Version change: 1.0.0 → 2.0.0 (MAJOR)

Rationale: owner-directed recreation redefines the principle set: two new
non-negotiables (Immutable Backend Stack, Curated Agent Skills Governance),
the frontend principle redefined from "standards" to an immutable stack with
a hard package-manager line, the pedagogy principle expanded (dual
interaction, server-validation wording), and the old quality/testing
principle absorbed into new Execution Red Lines & Verification Gates. Old
Principle I (Full-Stack Vertical Slices) is removed as a principle and
preserved as workflow guidance. Backward-incompatible redefinitions plus a
principle removal → MAJOR.

Modified principles:
  - I. Full-Stack Vertical Slices → removed as a principle; delivery model
    preserved under Development Workflow & Quality Gates
  - II. Angular 22 Frontend Standards → II. Immutable Frontend Stack
    (Angular 22) — expanded: pnpm-only hard line, mandated interactivity
    libraries, lucide incompatibility substitute clause
  - III. Scaffolded Micro-Learning Flow → IV. Pedagogical & Interactive UX
    Standards — expanded: dual drag/pointer + click/keyboard requirement
  - IV. Code Quality, Accessibility & Testing → absorbed into V. Execution
    Red Lines & Verification Gates; a11y specifics preserved under
    Development Workflow & Quality Gates
  - New I. Immutable Backend Stack (Go 1.27.4)
  - New III. Curated Agent Skills Governance (.agents/skills/)

Added sections: none (SECTION_2/SECTION_3 names retained; frontend bundle
budgets moved from Technology Stack to Development Workflow & Quality Gates)

Removed sections: none (a stray `[cite: 10]` artifact in the source input
was dropped as non-content)

Follow-up TODOs:
  1. Principle III routes to 7 skills not installed in .agents/skills/
     (go-architecture, go-modern, go-data, go-error-handling, go-testing,
     ngrx-store-patterns, angular-cdk-drag-drop): install them or amend the
     routing table.
  2. lucide-angular substitute clause in Principle II: confirm or strike.
     lucide-angular@1.0.0 is NgModule-only (peers Angular 13–21) and
     unusable on Angular 22; the A1 feature plan records the inline-SVG
     LucideIconComponent substitute.
  3. Principle I's write-connection rule (SetMaxOpenConns(1) on write
     connections or explicit transactions) is stricter than current stores
     (pool of 4 with per-connection pragmas): aligning store code is a
     deferred code change, out of scope for this constitution-only update.
-->

# LMS-App Constitution

A CEFR-based Learning Management System delivered as a monorepo: an Angular 22
web client, Go backend services (`gateway-auth`, `lms-core`), SQLite storage,
and GitHub Actions CI/CD to a Termux phone runtime behind Nginx. The stacks
below are immutable: changing the pinned backend/frontend stacks or the
approved dependency set requires a constitution amendment, not a local
workaround.

## Core Principles

### I. Immutable Backend Stack (Go 1.27.4) (NON-NEGOTIABLE)

- **Build & runtime**: Go 1.27.4 (pinned in `backend/go.work`); every binary
  MUST compile with `CGO_ENABLED=0` — pure Go, zero CGO dependencies.
- **HTTP layer**: Go standard library `net/http` exclusively. Routing uses
  Go 1.22+ `http.ServeMux` method and path patterns (e.g.
  `GET /api/learning/units/{id}`). External HTTP routers — `chi`, `gin`,
  `echo`, `fiber` — are prohibited.
- **Database**: SQLite 3 via pure-Go `modernc.org/sqlite` (`v1.63.0+`),
  configured with `journal_mode=WAL`, `foreign_keys=ON`, `busy_timeout=5000`.
  Write connections MUST use `SetMaxOpenConns(1)` or explicit transactions to
  prevent `SQLITE_BUSY`. CGO SQLite drivers (e.g. `mattn/go-sqlite3`) are
  prohibited.
- **Approved Go dependencies**: `modernc.org/sqlite`,
  `github.com/golang-jwt/jwt/v5` (JWT auth with explicit valid signing
  methods), `golang.org/x/crypto` (bcrypt), `github.com/google/uuid`, and
  `github.com/stretchr/testify` (assertions/mocks in tests). Do not add new
  Go modules without explicit approval.
- **Clean layering**: domain models, pedagogical rules, and sentinel errors
  MUST be free of `net/http` and `database/sql` imports. Domain errors map
  consistently to structured JSON responses at the HTTP boundary.

Rationale: `CGO_ENABLED=0` is what makes ARM64 cross-builds to Termux
hermetic; stdlib routing and pure-Go drivers keep the dependency surface
auditable; clean layering keeps pedagogy rules testable without HTTP or SQL.

### II. Immutable Frontend Stack (Angular 22) (NON-NEGOTIABLE)

- **Framework**: Angular 22 with standalone components exclusively. New
  control flow (`@if`, `@for`, `@switch`), `inject()`, Signals (`signal`,
  `computed`, `input`, `output`), and `ChangeDetectionStrategy.OnPush`.
  `NgModule` and legacy structural directives (`*ngIf`, `*ngFor`, `*ngSwitch`)
  are prohibited.
- **State management**: `@ngrx/signals` (`signalStore`, `withState`,
  `withComputed`, `withMethods`, `rxMethod`). Legacy NgRx stores/reducers and
  `BehaviorSubject`-based services for feature state are prohibited; RxJS is
  reserved for genuinely async/event streams.
- **UI & styling**: Tailwind CSS as the primary styling system, plus existing
  Angular Material components where configured.
- **Interactivity**: `@angular/cdk/drag-drop` for drag exercises;
  `canvas-confetti` for summary rewards; native Web Speech API
  (`window.speechSynthesis`, `en-US`, 0.8× slow-playback toggle) for
  pronunciation.
- **Icons**: `lucide-angular`. Where the pinned release is incompatible with
  Angular 22 (NgModule-based, peers Angular 13–21), the standalone inline-SVG
  `LucideIconComponent` carrying lucide path data — as recorded in the feature
  plan's complexity tracking — is the approved substitute.
- **Package manager**: `pnpm` exclusively (`pnpm install`, `pnpm add`,
  `pnpm test`, `pnpm build`; `packageManager: pnpm@12.21.0`). `npm`, `npx`,
  and `yarn` are prohibited.

Rationale: the pinned Angular 22 idiom set and a single package manager keep
contributions — human or agent — uniform, and keep the bundle inside
production budgets.

### III. Curated Agent Skills Governance (`.agents/skills/`) (NON-NEGOTIABLE)

- **Phase isolation**: technical skills MUST NOT be loaded during `specify` or
  `clarify` — those phases stay focused on functional and pedagogical
  requirements. Skill usage is enforced strictly during `plan`, `tasks`, and
  `implement`.
- **On-demand routing**: load only the 2–3 skills relevant to the active
  subtask:
  - **Go backend & SQLite**: `go-architecture`, `go-modern`, `go-data`,
    `go-error-handling`, `go-testing`
  - **Angular 22 & state**: `angular-developer`, `ngrx-store-patterns`,
    `angular-cdk-drag-drop`
  - **UI/UX & TypeScript**: `ui-ux-pro-max`, `tailwind-design-system`,
    `typescript-advanced-types` (plus `angular-material-developer` if
    installed)
- **Availability**: a skill is only loadable when present in `.agents/skills/`.
  When a routed skill is not installed, record it as a follow-up and proceed
  with the installed subset; never improvise skill guidance.

Rationale: phase isolation keeps specs requirement-focused; narrow routing
keeps agent context small and guidance current.

### IV. Pedagogical & Interactive UX Standards (NON-NEGOTIABLE)

- **Scaffolded micro-learning**: every learning unit MUST follow the sequence
  Brief Visual Theory → Guided Interactive Practice → Immediate Explanatory
  Feedback → Summary & XP Reward.
- **Server-side validation**: every exercise submission MUST be validated
  server-side and return a clear explanation of *why* the answer is correct or
  incorrect. The client never grades.
- **Dual interaction**: every interactive exercise (drag-and-drop, matching
  puzzle, guess-the-word) MUST provide both drag/pointer and accessible
  click/keyboard interaction paths.

Rationale: the CEFR pedagogy model depends on consistent scaffolding;
unexplained feedback teaches nothing; single-modality input excludes learners.

### V. Execution Red Lines & Verification Gates (NON-NEGOTIABLE)

Windows 11 + local LLM discipline:

- **Minimal, targeted edits**: never rewrite or refactor unrelated files
  outside the active feature scope.
- **Strict typing**: strict TypeScript (never `any`; strict compiler options
  stay enabled) and idiomatic Go error handling (never ignore errors with
  `_`).
- **Verification gates**: run cross-platform / PowerShell-safe verification —
  `go test ./...` (per module under `backend/go.work`, i.e. from
  `backend/lms-core` and `backend/gateway-auth`), `pnpm test`, `pnpm build` —
  and ensure all tests pass before marking implementation tasks complete.

Rationale: an unattended, solo-maintained monorepo shipping via CI/CD has no
staging environment; the verification gate is the only defense, and minimal
edits keep LLM-generated changes reviewable.

## Technology Stack & Architecture Constraints

- **Backend**: Go 1.27.4 single `go.work` workspace (modules: `gateway-auth`,
  `lms-core`, `shared`); one SQLite database per service (WAL mode),
  migrations run at startup.
- **Auth boundary**: JWT issued/validated by `gateway-auth` (access 15 min,
  refresh 7 days, secure cookies in production). All `/api/lms/*` routes pass
  gateway JWT middleware before reverse-proxying to `lms-core`, which sits
  behind `TrustedGatewayMiddleware` and is never publicly exposed.
- **Content model**: CEFR levels A1–C2; hierarchy `Units → Lessons →
  Exercises`; `courses` carries a `language` column (multi-language ready,
  English A1 seeded first). Grading is server-side; attempt/submission tables
  are append-only.
- **Topology & deployment**: Nginx (`:8080`) is the single public entry
  (static `dist/` + `/api/` proxy); `gateway-auth` listens on `:8081`,
  `lms-core` on `:8082`. ARM64 Linux binaries (`CGO_ENABLED=0`) deploy via
  GitHub Actions + Tailscale SSH (`:8022`) + rsync to Termux, supervised by
  `sv`. Any change to public API paths or ports MUST update
  `deploy/nginx.conf` and the workflow set together.

## Development Workflow & Quality Gates

- **Vertical slices**: features are planned and implemented per
  `docs/plan/a1-english-vertical-slices.md` — each slice is a vertical
  increment (database + API + UI in one change) that ends demoable and
  deployable; contract alignment across layers is verified within the slice.
- **Test gates per slice**: new/changed backend endpoints ship with store +
  handler + real-router integration tests (temp SQLite, mocked store
  interface); new/changed frontend stores ship with store tests; content
  additions ship with a seed-data QA pass.
- **Spec/plan reviews**: verify each slice's migration, endpoint contract, and
  UI models are mutually consistent before implementation starts.
- **Accessibility & motion gates**: a11y audit (keyboard/touch paths, focus
  management, ARIA live regions for answer results, WCAG AA,
  `prefers-reduced-motion`) is part of every feature slice, not a final-phase
  afterthought. Animations prefer CSS/Tailwind transitions and keyframes over
  `@angular/animations` JS to protect the bundle budget.
- **Frontend budgets**: initial bundle ≤ 500 kB warning / 1 MB error;
  component styles ≤ 4 kB / 8 kB; `outputHashing: all`; feature routes
  lazy-loaded.

## Governance

This constitution supersedes all other project practices, templates, and
ad-hoc conventions. Where a spec, plan, or task conflicts with a principle
above, the constitution wins and the conflict MUST be resolved before
implementation.

- **Amendment procedure**: amendments require (1) a written change to this
  file with an updated Sync Impact Report, (2) a version bump per the policy
  below, and (3) propagation review of dependent specs/templates affected by
  the change.
- **Versioning policy**: semantic versioning — MAJOR for removed or redefined
  principles with backward-incompatible governance impact; MINOR for added
  principles or materially expanded guidance; PATCH for clarifications and
  non-semantic wording fixes.
- **Compliance review**: every spec, plan, and task review MUST check the
  change against the five Core Principles and record violations as blocking
  issues. Exceptions require an amendment, not a silent waiver.

**Version**: 2.0.0 | **Ratified**: 2026-12-06 | **Last Amended**: 2026-12-06