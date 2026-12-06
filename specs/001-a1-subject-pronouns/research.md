# Research: A1 Subject Pronouns Learning Module

Decisions for every genuine unknown the spec leaves open, from the four
reader findings and direct verification of the installed packages.

## 1. How `/api/learning/*` gets behind the gateway auth boundary

**Decision**: lms-core serves the literal `/api/learning/*` paths;
gateway-auth adds one line, `mux.Handle("/api/learning/", requireAuth(lmsProxy))`,
reusing the already-built proxy instance.

**Rationale**: `NewMSReverseProxy` uses `SetURL` only (no path rewriting), and
`AuthMiddleware` + the proxy's header strip/re-inject already provide JWT
validation and anti-spoofed `X-User-*` identity. One line reuses all of it.

**Alternatives considered**: remapping to `/api/lms/learning/*` (renames the
pinned endpoints — forbidden); a second proxy instance (needless duplication);
frontend calling lms-core directly (breaks the trust boundary).

## 2. JSON casing for the new learning API

**Decision**: all new learning endpoints speak camelCase JSON
(`correct`, `explanation`, `correctAnswer`, `pointsEarned`), matching the
pinned contract; new TypeScript models mirror it. Existing endpoints stay
snake_case, untouched.

**Rationale**: the request pins camelCase verbatim; a mixed-casing payload
family inside one feature is worse than a deliberate feature-level divergence.

**Alternatives considered**: snake_case everywhere (violates the pinned
contract); per-field mixing (worst of both).

## 3. Identity, keys, and cross-database references

**Decision**: `user_id` columns are plain TEXT with no foreign key (users live
in gateway-auth's separate SQLite DB while `foreign_keys(ON)` is set on
lms-core). Content rows use stable TEXT slug ids from the seed
(`a1-u1`, `a1-u1-l1`, `a1-u1-l1-e1`, …). `student_lesson_progress` carries
`UNIQUE(user_id, lesson_id)`.

**Rationale**: matches the existing separate-DB architecture and TEXT-PK
precedent (`cefr_levels.code`, gateway `users.id`).

**Alternatives considered**: shared database (out of scope, risky); integer
autoincrement ids (no precedent, unstable across re-seeds).

## 4. Migration layout and the existing migration tests

**Decision**: two new files — `002_learning_schema.sql` (5 tables) and
`003_seed_a1_unit1.sql` (unit + 2 lessons with `theory_content_json` + 12
exercises, `INSERT OR IGNORE`). The migration-count/version assertions in
`sqlite_test.go`, `migration_rollback_test.go`, and `level_store_test.go` get
updated to the new counts.

**Rationale**: migrations are embedded and run lexically in one transaction
each; seeding in the migration is the established pattern (`001_init_levels.sql`).
Existing `.sql` files stay immutable; test assertions are code, not migrations.

**Alternatives considered**: a separate seed step (no such mechanism exists);
one giant migration (schema and content are easier to review apart).

## 5. Where grading lives

**Decision**: a new `backend/lms-core/internal/service/grading.go` package with
pure functions per exercise type (`drag_drop_sentence`, `matching_puzzle`,
`guess_the_word`, `multiple_choice`) plus `grading_test.go`; handlers call it.

**Rationale**: the constitution requires domain/service separation; lms-core
has no service layer yet (gateway-auth is the precedent). Pure functions are
directly unit-testable without mocks.

**Alternatives considered**: grading inside the handler (layer violation);
inside the store (persists domain logic into SQL layer).

## 6. "Authenticated student" enforcement

**Decision**: the learning handler checks the trusted user's role and answers
403 for non-student roles. No gateway change.

**Rationale**: `TrustedGatewayMiddleware` defaults role to `student` and never
checks it; FR-004 requires an authenticated student, and a handler-side check
satisfies it without inventing new boundary machinery.

**Alternatives considered**: role check in gateway middleware (affects every
route, beyond scope); ignoring roles (violates FR-004).

## 7. The `?level=A1` query parameter

**Decision**: optional; validated against A1–C2 (400 on invalid); defaults to
the trusted user's level when absent. It filters the catalog only — it never
drives identity or unlocking.

**Rationale**: identity comes from headers; the query param is a catalog
filter, so validating its domain is enough.

**Alternatives considered**: clamping to the user's level (spec never asks;
over-restrictive); ignoring it (breaks the pinned contract).

## 8. Request-body decoding in lms-core

**Decision**: port a minimal `decodeJSON` into lms-core transport (1 MiB
`MaxBytesReader`, single JSON object). The submit request struct has one
`answer json.RawMessage` field decoded with `DisallowUnknownFields` on the
envelope only; per-type answer shape is validated inside the grader, returning
400 on mismatch.

**Rationale**: lms-core has no decoder today; heterogeneous per-type payloads
cannot live in strict structs, and the spec requires malformed payloads to
produce validation errors, not crashes.

**Alternatives considered**: strict per-type structs (cannot express
heterogeneous payloads); copying the gateway decoder verbatim with global
`DisallowUnknownFields` (turns payload mismatches into decode errors, losing
the pedagogical 400 path).

## 9. Duplicate submissions and idempotent completion

**Decision**: submissions are append-only (insert never update/delete); the
store checks for an existing graded submission for (user, exercise) first and
the handler answers 409 on duplicates. `complete` runs in a transaction with
`INSERT … ON CONFLICT(user_id, lesson_id) DO UPDATE`, awarding XP only on the
first transition to COMPLETED; re-completing returns the current summary
(200, no double XP).

**Rationale**: keeps the append-only guarantee and the spec's one-graded-
submission policy; lms-core has no transaction precedent, so the store method
owns the `BeginTx` (gateway `user_store.go` is the pattern).

**Alternatives considered**: last-write-wins (loses the 409 rule); DB trigger
for idempotency (opaque).

## 10. Breaking `NewRouter` signature and gateway test gap

**Decision**: update the `NewRouter(...)` call sites in lms-core's
`router_test.go` and `integration_test.go` (existing tests, part of the
change). No new gateway test infrastructure; FR-010's integration tests run
through lms-core's real router with `X-User-*` headers.

**Rationale**: the gateway has no router tests at all today; building that
infrastructure is unrequested scope. The recorded concern keeps it visible.

**Alternatives considered**: adding a gateway `router_test.go` (new infra,
scope creep); avoiding the signature change (worse API).

## 11. Frontend routing shape

**Decision**: two flat lazy sibling routes — `learning` (catalog) and
`learning/:lessonId` (player), both `canActivate: [authGuard]` — inserted
before the terminal `**` redirect in `app.routes.ts`.

**Rationale**: the router is flat today with no `loadChildren` precedent; two
siblings need no shell component and respect the catch-all ordering trap.

**Alternatives considered**: nested `loadChildren` feature routes (new
pattern, more ceremony for two screens).

## 12. Icons: `lucide-angular` is unusable as installed

**Decision**: a small standalone `LucideIconComponent` renders inline lucide
SVG path data for the handful of icons used (speaker, check, cross, hint,
arrow, reset). Verified: installed `lucide-angular@1.0.0` exports an
NgModule-based `LucideAngularModule`, its icon components carry no
`standalone` flag, and its peer range is `@angular/core 13.x - 21.x`.

**Rationale**: the constitution mandates standalone-only and lucide icons;
the installed package cannot satisfy both. Inline lucide path data keeps the
visual language with zero new dependencies. Recorded as a justified
violation in the plan's Complexity Tracking.

**Alternatives considered**: `LucideAngularModule.pick()` (prohibited
NgModule); `mat-icon` alone (not lucide); upgrading the package (no verified
Angular 22-compatible release, and the change-level rule bars new
dependencies).

## 13. Confetti, motion, and jsdom

**Decision**: `canvas-confetti` fires once on summary entry, skipped when
`prefers-reduced-motion: reduce` matches; tests mock the module. All
animations (slide-up feedback, snap/lock, card transitions) are CSS/Tailwind
keyframes with a reduced-motion disable, no `@angular/animations`.

**Rationale**: docs/plan and the constitution both prefer CSS motion for the
bundle budget; confetti under jsdom needs a stub either way.

**Alternatives considered**: `@angular/animations` (bundle budget, future
direction); skipping confetti (explicitly requested).

## 14. New-code style baseline

**Decision**: new frontend code follows `frontend/AGENTS.md`, not the legacy
components: no `standalone: true`/explicit `OnPush` (v22 defaults), `@Service`
decorator for new singletons, `input()`/`output()`, `inject()`, native control
flow, `computed()`/`patchState` only. New store tests use TestBed with mocked
`LearningApiService`/`SpeechService` (first signalStore test in the repo).

**Rationale**: AGENTS.md is the current project rule; the legacy files
(dashboard, login) predate it and must not be copied.

**Alternatives considered**: mirroring legacy decorators (forbidden drift).

## 15. Constitution naming conflict (`courses`, `exercise_attempts`)

**Decision**: the request's pinned schema (`units`, `lessons`, `exercises`,
`student_lesson_progress`, `exercise_submissions`) wins; the constitution's
descriptive §Technology-Stack content model and the docs/plan sketch are
superseded for this feature. A constitution amendment to realign the prose is
a follow-up, not part of this change.

**Rationale**: governance says conflicts are resolved before implementation;
the verbatim user request is the most recent governance intent, and the
constitution's four Core Principles are all honored.

**Alternatives considered**: amending the constitution inside this run (out
of the companion pipeline's scope); adding both schemas (duplication).

## 16. Seed content and XP economy

**Decision**: 10 points per exercise (seeded); Lesson 1 `xp_reward` 50,
Lesson 2 `xp_reward` 75. Lesson XP total = sum of earned exercise points +
`xp_reward` on completion. Theory cards carry `pronoun`, `spanish`, `rule`,
`example` fields; exercises carry per-type `payload_json` (words + slots for
drag-drop; clue/pronoun pairs for matching; target word, clue, hintFirst,
hintTip for guess-the-word) and a grammar `explanation` string.

**Rationale**: the request fixes counts and types but not the economy; small
round numbers keep the summary screen legible for A1 beginners.

**Alternatives considered**: streak-multiplied XP (spec tracks streak as
display-only).