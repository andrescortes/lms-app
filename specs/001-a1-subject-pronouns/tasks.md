# Tasks: CEFR A1 Learning Module — Unit 1 Subject Pronouns

**Scale note**: Oversized change — ~40 files across `backend/lms-core`,
`backend/gateway-auth`, and `frontend/src/app`. The whole backend is
Foundational because all four endpoints share one handler/router/wiring file
set, and the shared frontend plumbing (models, API service, speech service) is
built before any story UI. Frontend page/component files are split so each
story owns its own components and specs. Watch for: the pinned camelCase
submit contract, migration-count assertions in existing store tests, the
breaking `NewRouter` signature, and the installed `lucide-angular`
incompatibility (inline-SVG `LucideIconComponent` instead, per plan Complexity
Tracking).

## Phase 1: Setup

**Wave 1 — independent:**

- [x] **T001** [P] Confirm both suites are green before any change: `go test ./...` in `backend/` (go.work covers gateway-auth, lms-core, shared) and `pnpm test` + `pnpm build` in `frontend/`; record any failure as pre-existing · (no files)

## Phase 2: Foundational

Files: `backend/lms-core/internal/store/migrations/002_learning_schema.sql`,
`003_seed_a1_unit1.sql`, `internal/model/learning.go`,
`internal/store/store.go`, `learning_store.go`, `learning_store_test.go`,
`sqlite_test.go`, `migration_rollback_test.go`, `level_store_test.go`,
`internal/service/grading.go`, `grading_test.go`,
`internal/transport/response.go`, `testutil.go`, `learning_handler.go`,
`learning_handler_test.go`, `router.go`, `router_test.go`,
`integration_test.go`, `cmd/api/main.go`,
`backend/gateway-auth/internal/transport/router.go`,
`frontend/src/app/core/models/learning.model.ts`,
`core/services/learning-api.service.ts`, `core/services/speech.service.ts`.

**Wave 1 — independent (different files):**

- [x] **T002** [P] [US1] Schema migration creating the five pinned tables `units`, `lessons`, `exercises`, `student_lesson_progress`, `exercise_submissions` with the pinned columns, TEXT slug PKs, plain-TEXT `user_id` (no FK), `UNIQUE(user_id, lesson_id)`, `UNIQUE(user_id, exercise_id)` (FR-001, FR-002) · `backend/lms-core/internal/store/migrations/002_learning_schema.sql`
- [x] **T003** [P] [US1] Learning DTO models with the pinned camelCase JSON tags (`correct`, `explanation`, `correctAnswer`, `pointsEarned`) plus row/response structs for units, lessons, exercises, progress, submissions · `backend/lms-core/internal/model/learning.go`
- [x] **T004** [P] [US2] Mount the authenticated `/api/learning/` proxy route reusing the existing `lmsProxy` instance; no path rewriting, no trust-boundary change (FR-009) · `backend/gateway-auth/internal/transport/router.go`
- [x] **T005** [P] [US1] Port a minimal `decodeJSON` helper into transport: 1 MiB `MaxBytesReader`, single JSON object, no global `DisallowUnknownFields` · `backend/lms-core/internal/transport/response.go`
- [x] **T006** [P] [US1] TypeScript learning models mirroring the camelCase API contract (unit, lesson, exercise, submit response, progress summary) · `frontend/src/app/core/models/learning.model.ts`
- [x] **T007** [P] [US4] `SpeechService` (`@Service`) wrapping `window.speechSynthesis`: en-US voice selection, 0.8x slower rate option, `supported` signal, graceful degradation when the API is missing or errors (FR-013) · `frontend/src/app/core/services/speech.service.ts`

**⟶ Wait for Wave 1 to finish, then:**

**Wave 2 — independent (different files):**

- [x] **T008** [P] [US1] `LearningStoreInterface` (units with progress, lesson with exercises, record submission, complete lesson) + compile-time assertion · `backend/lms-core/internal/store/store.go`
- [x] **T009** [P] [US1] Seed migration: Unit `a1-u1` "Subject Pronouns", Lessons `a1-u1-l1` "Singular Pronouns (I, You, He, She, It)" (xp_reward 50) and `a1-u1-l2` "Plural Pronouns & Review (We, You, They)" (xp_reward 75) with `theory_content_json` cards, and 12 exercises (L1: 2 `drag_drop_sentence`, 2 `matching_puzzle`, 2 `guess_the_word`; L2: mixed including review), `INSERT OR IGNORE` (FR-003) · `backend/lms-core/internal/store/migrations/003_seed_a1_unit1.sql`
- [x] **T010** [P] [US1] Pure per-type graders for `drag_drop_sentence` (slot ordering), `matching_puzzle` (full pair correctness), `guess_the_word` (case-insensitive word match), `multiple_choice` (option selection), each returning correct/explanation/correctAnswer/points, with unit tests covering all four types plus malformed-answer inputs (FR-002, FR-007) · `backend/lms-core/internal/service/grading.go`, `grading_test.go`
- [x] **T011** [P] [US1] `LearningApiService` (`@Service`, baseUrl `/api/learning`): `getUnits(level)`, `getLesson(lessonId)`, `submitAttempt(exerciseId, answer)`, `completeLesson(lessonId)` returning typed Observables (FR-004–FR-008 client side) · `frontend/src/app/core/services/learning-api.service.ts`

**⟶ Wait for Wave 2 to finish, then:**

**Wave 3 — independent (different files):**

- [x] **T012** [P] [US1] `LearningStore` over `*sql.DB`: load units with per-student progress, load lesson with ordered exercises, record submission with duplicate guard, transactional idempotent completion awarding XP once; store tests on a temp SQLite DB with the seeded migrations (duplicate submit, double complete, partial progress) · `backend/lms-core/internal/store/learning_store.go`, `learning_store_test.go`
- [x] **T013** [P] [US1] `MockLearningStore` func-field mock + compile assertion in transport test helpers · `backend/lms-core/internal/transport/testutil.go`
- [x] **T014** [P] [US1] Update migration-count/version assertions for the two new migrations in the existing store tests (assertions are code, not immutable migrations) · `backend/lms-core/internal/store/sqlite_test.go`, `migration_rollback_test.go`, `level_store_test.go`

**⟶ Wait for Wave 3 to finish, then:**

**Wave 4 — single task:**

- [x] **T015** [US1] `LearningHandler` with all four pinned endpoints: `GET /api/learning/units?level=A1` (validates level A1–C2, defaults to trusted level, includes completion status), `GET /api/learning/lessons/{lessonId}` (answer keys and grading data stripped), `POST /api/learning/exercises/{exerciseId}/submit` (decodeJSON envelope, grader call, 409 on duplicate, 400 on malformed, persists submission), `POST /api/learning/lessons/{lessonId}/complete` (idempotent, returns updated summary); 401 without trusted user, 403 for non-student roles, 404 for unknown ids; handler unit tests with the mock covering success, duplicate, malformed, not-found, and role cases (FR-004–FR-009) · `backend/lms-core/internal/transport/learning_handler.go`, `learning_handler_test.go`

**⟶ Wait for Wave 4 to finish, then:**

**Wave 5 — single task:**

- [x] **T016** [US1] Register the four learning routes in `NewRouter` (new parameter, Go 1.22 method patterns, wrapped in `TrustedGatewayMiddleware`), wire store → handler → router in `main.go`, update every existing `NewRouter(...)` call site in `router_test.go` · `backend/lms-core/internal/transport/router.go`, `backend/lms-core/cmd/api/main.go`, `backend/lms-core/internal/transport/router_test.go`

**⟶ Wait for Wave 5 to finish, then:**

**Wave 6 — single task:**

- [x] **T017** [US1] Learning integration tests through the real router against a temp SQLite DB: all four endpoints end to end, plus duplicate-submit 409, double-complete idempotence, unknown-lesson 404, malformed-payload 400, and missing-auth 401 (FR-010) · `backend/lms-core/internal/transport/integration_test.go`

**Checkpoint**: the backend learning API is complete, seeded, and tested; shared frontend plumbing (models, API service, speech) is ready. No UI yet.

## Phase 3: User Story 1 — Play a full pronoun lesson end to end (P1)

Files: `frontend/src/app/app.routes.ts`,
`features/learning/lesson-player.component.{ts,html,scss}`,
`features/learning/components/lucide-icon.component.ts`,
`speak-button.component.ts`,
`theory-cards.component.{ts,html,scss}`,
`drag-drop-sentence.component.{ts,html,scss}`,
`matching-puzzle.component.{ts,html,scss}`,
`guess-the-word.component.{ts,html,scss}`,
`feedback-banner.component.{ts,html,scss}`,
`lesson-summary.component.{ts,html,scss}`,
`core/store/lesson-player.store.ts` + `.spec.ts`, and the colocated
`*.component.spec.ts` files listed under Tests.

### Tests

- [x] **T018** [P] [US1] `LessonPlayerStore` tests with a mocked `LearningApiService`: step lifecycle `theory | practice | summary`, exercise index advance, streak counter, hints used, XP earned, computed progress percentage, submit flow wiring the pinned response fields, complete flow (FR-012, FR-020) · `frontend/src/app/core/store/lesson-player.store.spec.ts`
- [x] **T019** [P] [US1] `DragDropSentenceComponent` tests: tap a word chip then a slot places it, tapping a placed chip returns it to the bank, slot order builds the sentence, keyboard operability (FR-015, FR-020, FR-021) · `frontend/src/app/features/learning/components/drag-drop-sentence.component.spec.ts`
- [x] **T020** [P] [US1] `MatchingPuzzleComponent` tests: tapping a clue tile then a pronoun tile attempts a pair, correct pairs lock visually, incorrect pairs reset with feedback (FR-016, FR-020, FR-021) · `frontend/src/app/features/learning/components/matching-puzzle.component.spec.ts`
- [x] **T021** [P] [US1] `GuessTheWordComponent` tests: on-screen letter tiles fill slots, Hint reveals first letter then the grammar tip and stops when exhausted, physical keyboard input works (FR-017, FR-020, FR-021) · `frontend/src/app/features/learning/components/guess-the-word.component.spec.ts`
- [x] **T022** [P] [US1] `TheoryCardsComponent` tests: one card per pronoun with Spanish meaning (togglable), usage rule, example sentence, audio control; practice locked until theory is started (FR-014) · `frontend/src/app/features/learning/components/theory-cards.component.spec.ts`
- [x] **T023** [P] [US1] `FeedbackBannerComponent` tests: green when correct, amber when incorrect, server explanation always shown, correct answer revealed when wrong, pronunciation button, Continue button, ARIA live-region announcement and focus move to Continue (FR-018, FR-021, SC-002) · `frontend/src/app/features/learning/components/feedback-banner.component.spec.ts`
- [x] **T024** [P] [US1] `LessonSummaryComponent` tests: `canvas-confetti` fires once on entry (mocked module) and is skipped under `prefers-reduced-motion`, accuracy percentage, XP earned, best streak, continue-to-next-lesson button (FR-019) · `frontend/src/app/features/learning/components/lesson-summary.component.spec.ts`

### Implementation

**Wave 1 — independent (different files):**

- [x] **T025** [P] [US1] `LessonPlayerStore`: `signalStore({providedIn:'root'})` with `withState`/`withComputed`/`withMethods` per the `auth.store.ts` pattern, tracking step, exercise index, streak, hints, XP, progress %, submit/complete via `LearningApiService` (FR-012) · `frontend/src/app/core/store/lesson-player.store.ts`
- [x] **T026** [P] [US1] Standalone `LucideIconComponent` rendering inline lucide SVG path data for the icons used (speaker, check, cross, hint, arrow, reset); no NgModule, no new dependency (plan Complexity Tracking) · `frontend/src/app/features/learning/components/lucide-icon.component.ts`
- [x] **T027** [P] [US1] `SpeakButtonComponent`: speaker control using `SpeechService`, normal and 0.8x slow modes, hidden/disabled when `SpeechService.supported` is false (FR-013, FR-014) · `frontend/src/app/features/learning/components/speak-button.component.ts`

**⟶ Wait for Wave 1 to finish, then:**

**Wave 2 — independent (different files):**

- [x] **T028** [P] [US1] `DragDropSentenceComponent`: CDK drag-drop word-bank chips into drop slots plus tap-to-place for touch/keyboard, emits the built sentence (FR-015, FR-021) · `frontend/src/app/features/learning/components/drag-drop-sentence.component.{ts,html,scss}`
- [x] **T029** [P] [US1] `MatchingPuzzleComponent`: clue tiles paired with pronoun tiles by drag or tap, snap/lock on correct, reset on incorrect, emits the pairing result (FR-016, FR-021) · `frontend/src/app/features/learning/components/matching-puzzle.component.{ts,html,scss}`
- [x] **T030** [P] [US1] `GuessTheWordComponent`: letter-slot puzzle with contextual clue, on-screen letter keyboard/tiles, progressive Hint control (first letter, then grammar tip, then exhausted), audio cue, emits the typed word (FR-017, FR-021) · `frontend/src/app/features/learning/components/guess-the-word.component.{ts,html,scss}`

**⟶ Wait for Wave 2 to finish, then:**

**Wave 3 — independent (different files):**

- [x] **T031** [P] [US1] `TheoryCardsComponent`: interactive flashcards per pronoun with color-coded badges, Spanish translation toggle, example sentence with audio, completion gate before practice (FR-014) · `frontend/src/app/features/learning/components/theory-cards.component.{ts,html,scss}`
- [x] **T032** [P] [US1] `FeedbackBannerComponent`: slide-up panel (CSS animation honoring `prefers-reduced-motion`), green/amber states, server explanation, correct-answer reveal, pronunciation button, Continue button, ARIA live region + focus management (FR-018, FR-021) · `frontend/src/app/features/learning/components/feedback-banner.component.{ts,html,scss}`
- [x] **T033** [P] [US1] `LessonSummaryComponent`: celebration screen with `canvas-confetti` on entry (skipped under reduced motion), accuracy %, XP earned, best streak, continue-to-next-lesson button (FR-019) · `frontend/src/app/features/learning/components/lesson-summary.component.{ts,html,scss}`

**⟶ Wait for Wave 3 to finish, then:**

**Wave 4 — single task:**

- [x] **T034** [US1] `LessonPlayerComponent`: three-stage shell (theory → practice → summary) driven by `LessonPlayerStore`, renders the matching game per exercise type, feedback banner between exercises, progress indicator; new-code style per `frontend/AGENTS.md` (no `standalone: true`, no explicit OnPush, `input()`/`output()`, `inject()`, native control flow) · `frontend/src/app/features/learning/lesson-player.component.{ts,html,scss}`

**⟶ Wait for Wave 4 to finish, then:**

**Wave 5 — single task:**

- [x] **T035** [US1] Lazy, sign-in-protected player route `learning/:lessonId` (`canActivate: [authGuard]`, `loadComponent`), inserted before the terminal `**` redirect (FR-011, player half) · `frontend/src/app/app.routes.ts`

**Checkpoint**: Lesson 1 is playable end to end at `/learning/a1-u1-l1` — theory, six server-graded exercises with explanatory feedback, summary with confetti.

## Phase 4: User Story 2 — See the A1 curriculum with my progress (P1)

Files: `frontend/src/app/features/learning/learning-catalog.component.{ts,html,scss}`
(+ `.spec.ts`), `app.routes.ts` (catalog route only — US1 owns the file and
lands first; US2's wave appends sequentially, the two never run in parallel).

### Tests

- [x] **T036** [P] [US2] `LearningCatalogComponent` tests with a mocked `LearningApiService`: Unit 1 "Subject Pronouns" listed with both lessons in order, per-lesson completion status and score rendered from the server response, status survives a re-fetch (reload) with no client-side state, "Start lesson" navigates to the player route (FR-004 UI, SC-003) · `frontend/src/app/features/learning/learning-catalog.component.spec.ts`

### Implementation

**Wave 1 — single task:**

- [x] **T037** [US2] `LearningCatalogComponent`: A1 catalog listing Unit 1 with its lessons, completion status and score per lesson, loading/error/retry states, "Start lesson" navigation (US2) · `frontend/src/app/features/learning/learning-catalog.component.{ts,html,scss}`

**⟶ Wait for Wave 1 to finish, then:**

**Wave 2 — single task:**

- [x] **T038** [US2] Lazy, sign-in-protected catalog route `learning` (`canActivate: [authGuard]`, `loadComponent`), inserted before the terminal `**` redirect (FR-011 complete) · `frontend/src/app/app.routes.ts`

**Checkpoint**: the catalog is the entry point; completed lessons show persisted status and score after reload.

## Phase 5: User Story 3 — Practice plural pronouns in Lesson 2 (P2)

Files: `backend/lms-core/internal/transport/lesson2_integration_test.go`
(new file owned by this phase; Lesson 2 is seeded content, so no new
implementation files).

### Tests

- [x] **T039** [P] [US3] Lesson 2 integration tests through the real router: `GET /api/learning/lessons/a1-u1-l2` returns We/You (plural)/They theory cards and six mixed exercises in seeded order with answer keys stripped; submit grades each type exactly as Lesson 1; complete awards the 75 XP reward once and is idempotent (FR-003, FR-010) · `backend/lms-core/internal/transport/lesson2_integration_test.go`

**Checkpoint**: Lesson 2 is proven content-driven — the same engine serves it with no UI or handler changes.

## Phase 6: User Story 4 — Hear pronunciation at a slower speed (P2)

Files: `frontend/src/app/core/services/speech.service.spec.ts`,
`frontend/src/app/features/learning/components/speak-button.component.spec.ts`
(the implementation files are Foundational/US1-owned; any fix a test reveals
lands in those files, sequentially).

### Tests

- [x] **T040** [P] [US4] `SpeechService` tests: speech requested in an en-US voice, the slow option sets rate 0.8, and when `speechSynthesis` is missing or errors the service degrades without throwing (`supported` false, no crash) (FR-013, US4 scenarios 1–3) · `frontend/src/app/core/services/speech.service.spec.ts`
- [x] **T041** [P] [US4] `SpeakButtonComponent` tests: tapping the speaker plays the text, the slow control switches to 0.8x, and controls are hidden or disabled when speech is unsupported with nothing breaking (FR-013, US4 scenarios 1–3) · `frontend/src/app/features/learning/components/speak-button.component.spec.ts`

**Checkpoint**: pronunciation behavior (en-US voice, 0.8x slow, graceful degradation) is verified by dedicated tests.

## Phase 7: User Story 5 — Play with keyboard or touch only (P2)

Files: verification pass over the US1-owned game files
(`drag-drop-sentence`, `matching-puzzle`, `guess-the-word`,
`feedback-banner` components and specs). Sequential verification, no parallel
fan-out; fixes land in the owning files.

- [x] **T042** [P] [US5] Keyboard-only and tap-only audit of all three games and the feedback banner: focus moves predictably, every game is completable without a mouse (tap chip → tap slot, tap pair, on-screen/physical letter tiles), feedback is announced via the ARIA live region with focus moved to Continue, and all animations honor `prefers-reduced-motion`; fix gaps in place (FR-021, SC-005) · `frontend/src/app/features/learning/components/*` (US1-owned files)

**Checkpoint**: every exercise type is operable by keyboard only and by taps only, with announced feedback.

## Phase 8: Polish

- [x] **T043** [P] Run the full validation suites against the Success Criteria: `go test ./...` in `backend/`, `pnpm test` and `pnpm build` in `frontend/`; confirm SC-004 (backend suites green incl. error cases) and SC-006 (initial bundle at or below the 500 kB warning threshold) · (no new files)
- [x] **T044** [P] Audit all new code against FR-022 and the change-level rules: no `any`, no new npm/Go dependencies, standalone new style per `frontend/AGENTS.md` (no `standalone: true`, no explicit OnPush, `@Service`, `input()`/`output()`, host object, native control flow), gateway trust boundary intact (FR-022) · (no new files)

## Dependencies & Execution Order

- **Setup → Foundational → US1 → US2 → US3 → US4 → US5 → Polish**, strictly sequential.
- Foundational: Wave 1 (schema, Go models, gateway route, decodeJSON, TS models, speech service) blocks Wave 2 (store interface, seed, graders, API service); Wave 2 blocks Wave 3 (store impl, mocks, migration-assertion fixes); Wave 3 blocks Wave 4 (handler); Wave 4 blocks Wave 5 (router/main wiring); Wave 5 blocks Wave 6 (integration tests).
- US1: store/lucide-icon/speak-button (Wave 1) block the three games (Wave 2); games block theory/feedback/summary (Wave 3); those block the player shell (Wave 4) and the player route (Wave 5).
- US2 follows US1 (its acceptance needs a completable lesson); catalog component then catalog route.
- US3 depends only on Foundational (seed + engine); US4 on Foundational (speech service) and US1 (speak-button); US5 on US1 (games exist to audit); Polish last.
- `app.routes.ts` is owned by US1 (player route, T035) and touched once more by US2 (catalog route, T038), strictly sequential, never in a shared wave.

## Parallel Opportunities

Fan-out is possible only inside Foundational Waves 1–3 and US1 Waves 1–3,
where every task touches a disjoint file set. Everything else runs in
dependency order.

## Phase 9: Convergence

**Purpose**: Close the gap converge found between the shipped learning-UI
styling and the constitution's non-negotiable frontend standards (append-only;
no spec/plan edits, no existing task touched).

- [x] **T045** Migrate the learning feature's styling to the Constitution II stack per Constitution II (contradicts): Tailwind-first utility classes across all learning templates (player, catalog, theory, three games, feedback banner, summary, speak button), Angular Material on standard surfaces where they fit (buttons, cards, progress spinner, error display) keeping existing class hooks so test selectors stay valid, component SCSS retained only for what Tailwind cannot express (feedback slide-up @keyframes with prefers-reduced-motion guard), keep the inline-SVG LucideIconComponent per the plan's recorded lucide resolution, update any test assertions whose markup changes, and verify: all component/store specs green, `tsc --noEmit` clean, `ng build` clean with initial bundle ≤ 500 kB and every component style ≤ 4 kB
