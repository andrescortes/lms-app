<!--
SYNC IMPACT REPORT (temporary scratch material — remove before commit)
=====================================================================
Version change: (unversioned template scaffold) → 1.0.0 (initial ratification)
Rationale: the prior file was the raw constitution-template with every
placeholder unfilled and no project-specific content; this amendment
adopted the first substantive constitution. MAJOR-style break was not
applicable (no prior governance existed), so 1.0.0 is the initial baseline.

Modified principles:
  - [PRINCIPLE_1_NAME] → I. Full-Stack Vertical Slices (NON-NEGOTIABLE)
  - [PRINCIPLE_2_NAME] → II. Angular 22 Frontend Standards (NON-NEGOTIABLE)
  - [PRINCIPLE_3_NAME] → III. Scaffolded Micro-Learning Flow (NON-NEGOTIABLE)
  - [PRINCIPLE_4_NAME] → IV. Code Quality, Accessibility & Testing (NON-NEGOTIABLE)
  - [PRINCIPLE_5_NAME] → removed (template only had 5 example slots; project
    supplies exactly 4 non-negotiable standards)

Added sections:
  - Technology Stack & Architecture Constraints (SECTION_2)
  - Development Workflow & Quality Gates (SECTION_3)

Removed sections: none

Deferred items / TODOs: none.
-->

# LMS-App Constitution

A CEFR-based Learning Management System delivered as a monorepo: an Angular 22
web client, Go backend services (`gateway-auth`, `lms-core`), SQLite storage,
and GitHub Actions CI/CD to a Termux phone runtime behind Nginx.

## Core Principles

### I. Full-Stack Vertical Slices (NON-NEGOTIABLE)

Every feature slice MUST be a vertical increment that maintains strict contract
alignment across all three layers in the same change:

- **Database**: schema migrations AND matching seed data land with the feature.
- **Backend API**: endpoints expose the data with the exact contract the UI
  consumes (shapes, field names, error semantics).
- **Frontend UI**: models, services, stores, and components are built against
  that contract — never stubbed ahead of it and retrofitted later.

A slice is not "done" until database, API, and UI are demonstrably aligned and
demoable end-to-end. Rationale: the MVP ships slice-by-slice
(`docs/plan/a1-english-vertical-slices.md`); partial slices create contract
drift that stalls every downstream slice.

### II. Angular 22 Frontend Standards (NON-NEGOTIABLE)

The frontend (`frontend/`, project `lms-web`) MUST use:

- **Standalone components exclusively.** NgModules are prohibited — no
  `NgModule` classes, no module-based bootstrapping or route declarations.
- **New control flow only**: `@if`, `@for`, `@switch` (never `*ngIf`,
  `*ngFor`, `*ngSwitch`).
- **Signals and `@ngrx/signals`** for reactive state (stores, derived view
  state); RxJS is reserved for genuinely async/event streams.
- **`@angular/cdk/drag-drop`** for interactive exercises (e.g. word-order
  tasks) instead of hand-rolled drag logic.
- **Tailwind CSS + Angular Material** for responsive styling (mobile-first —
  the app runs on a phone).
- **`lucide-angular`** for all icons.

Rationale: these constraints keep the bundle inside production budgets
(initial ≤ 500 kB warning) and lock in Angular 22 idioms consistently.

### III. Scaffolded Micro-Learning Flow (NON-NEGOTIABLE)

Every learning view MUST follow the same scaffolded sequence:

1. **Brief Visual Theory** — short, visual presentation of the concept.
2. **Guided Interactive Practice** — learner applies it through an exercise.
3. **Immediate Explanatory Feedback** — every answer, right or wrong, MUST
   explain *why* it is correct or incorrect (server-graded feedback payload).
4. **Summary & XP Reward** — consolidation of what was learned plus XP/progress
   acknowledgment.

Pronunciation MUST use the Web Speech API (`window.speechSynthesis`, voice
locale `en-US`) for vocabulary items and example sentences, with a graceful
fallback when the API is unavailable. Rationale: the CEFR pedagogy model
depends on consistent scaffolding; unexplained feedback teaches nothing.

### IV. Code Quality, Accessibility & Testing (NON-NEGOTIABLE)

- **Strict TypeScript typing**: `any` is prohibited; strict compiler options
  stay enabled. Go code follows `internal/{config,model,service,store,transport}`
  layering.
- **Accessible interactions**: every game/exercise MUST support keyboard and
  touch interaction, with focus management and ARIA feedback (e.g. live
  regions for answer results). WCAG AA applies; animations respect
  `prefers-reduced-motion`.
- **Clean layer separation**: domain (models), service (business logic, e.g.
  server-side grading), and UI layers MUST NOT leak into each other. UI never
  grades answers — grading is server-side only.
- **Automated tests are mandatory** for backend endpoints (store, handler, and
  real-router integration tests) and for core frontend stores.

Rationale: quality gates here are the only defense for a solo-maintained
monorepo shipping via CI/CD without manual staging.

## Technology Stack & Architecture Constraints

- **Backend**: Go 1.27.4 single `go.work` workspace; standard-library
  `net/http` + `log/slog`; SQLite in WAL mode (`store.NewSQLiteDB`), one DB per
  service (`gateway-auth`, `lms-core`); migrations run at startup.
- **Auth boundary**: JWT issued/validated by `gateway-auth` (access 15 min,
  refresh 7 days, secure cookies in production). All `/api/lms/*` routes pass
  gateway JWT middleware before reverse-proxying to `lms-core`, which sits
  behind `TrustedGatewayMiddleware` and is never publicly exposed.
- **Content model**: CEFR levels A1–C2; hierarchy `Units → Lessons →
  Exercises`; `courses` carries a `language` column (multi-language ready,
  English A1 seeded first). Grading is server-side; `exercise_attempts` is
  append-only.
- **Frontend budgets**: initial bundle ≤ 500 kB warning / 1 MB error;
  component styles ≤ 4 kB / 8 kB; `outputHashing: all`; feature routes
  lazy-loaded.
- **Deployment**: ARM64 Linux binaries (`CGO_ENABLED=0`) via GitHub Actions +
  Tailscale SSH + rsync to Termux; services supervised by `sv`; Nginx is the
  single public entry (static files + `/api/` proxy). Any change to public API
  paths or ports MUST update `deploy/nginx.conf` and the workflow set together.

## Development Workflow & Quality Gates

- Features are planned and implemented as vertical slices per
  `docs/plan/a1-english-vertical-slices.md`; each slice ends demoable and
  deployable.
- **Test gates per slice**: new/changed backend endpoints ship with store +
  handler + integration tests (temp SQLite, mocked store interface,
  real-router integration); new/changed frontend stores ship with store tests.
  Content additions ship with a seed-data QA pass.
- **Spec/plan reviews** verify each slice's migration, endpoint contract, and UI
  models are mutually consistent before implementation starts.
- **Accessibility & motion gates**: a11y audit (keyboard/touch paths, ARIA,
  `prefers-reduced-motion`) is part of every feature slice, not a final-phase
  afterthought.
- Animations prefer CSS/Tailwind transitions and keyframes over
  `@angular/animations` JS to protect the bundle budget.

## Governance

This constitution supersedes all other project practices, templates, and ad-hoc
conventions. Where a spec, plan, or task conflicts with a principle above, the
constitution wins and the conflict MUST be resolved before implementation.

- **Amendment procedure**: amendments require (1) a written change to this
  file with an updated Sync Impact Report, (2) a version bump per the policy
  below, and (3) propagation review of dependent specs/templates affected by
  the change.
- **Versioning policy**: semantic versioning — MAJOR for removed or
  redefined principles with backward-incompatible governance impact; MINOR for
  added principles or materially expanded guidance; PATCH for clarifications
  and non-semantic wording fixes.
- **Compliance review**: every spec, plan, and task review MUST check the
  slice against the four Core Principles and record violations as blocking
  issues. Exceptions require an amendment, not a silent waiver.

**Version**: 1.0.0 | **Ratified**: 2026-12-06 | **Last Amended**: 2026-12-06