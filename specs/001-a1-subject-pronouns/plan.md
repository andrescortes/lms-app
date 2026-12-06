# Plan: CEFR A1 Learning Module — Unit 1 Subject Pronouns

**Scale note**: This change spans ~40 files across three areas — `backend/lms-core`
(new migration, store, service, handler, tests), `backend/gateway-auth` (one route
line), and `frontend/src/app` (models, two services, one store, one catalog and
one lesson-player feature with three game components). Watch for: the pinned
camelCase submit contract diverging from the legacy snake_case JSON convention,
the incompatible installed `lucide-angular`, migration-count assertions in
existing tests, and the breaking `NewRouter` signature change.

## Summary

Ship one vertical slice: a SQLite-backed learning schema seeded with A1 Unit 1
"Subject Pronouns" (2 lessons, 12 exercises), four REST endpoints on
`/api/learning/*` served by lms-core and exposed through the existing
authenticated gateway proxy, and an Angular 22 lesson player that walks
theory → practice → feedback → summary with CDK drag-drop games, server-side
grading, and Web Speech pronunciation. New frontend code follows
`frontend/AGENTS.md` (standalone-only new style, `@Service`, `input()`/`output()`,
signals); new backend code follows the lms-core four-layer pattern
(migration → store → handler → router).

## Project Structure

```
backend/
├── gateway-auth/internal/transport/router.go        (edit: +1 proxied subtree route)
└── lms-core/
    ├── cmd/api/main.go                              (edit: wire learning store/handler)
    └── internal/
        ├── model/learning.go                        (new: DTOs, camelCase JSON)
        ├── service/grading.go + grading_test.go     (new: pure per-type graders)
        ├── store/
        │   ├── store.go                             (edit: + LearningStoreInterface)
        │   ├── learning_store.go                    (new)
        │   ├── learning_store_test.go               (new)
        │   └── migrations/
        │       ├── 002_learning_schema.sql          (new: 5 tables)
        │       └── 003_seed_a1_unit1.sql            (new: unit, 2 lessons, 12 exercises)
        └── transport/
            ├── router.go                            (edit: 4 routes + signature)
            ├── response.go                          (edit: + decodeJSON helper)
            ├── learning_handler.go + _test.go       (new)
            ├── testutil.go                          (edit: + learning mocks)
            ├── integration_test.go                  (edit: learning subtests)
            ├── router_test.go                       (edit: NewRouter call sites)
            └── sqlite_test.go / migration_rollback_test.go / level_store_test.go
                                                      (edit: migration count/version assertions)
frontend/src/app/
├── app.routes.ts                                    (edit: 2 lazy routes before catch-all)
├── core/
│   ├── models/learning.model.ts                     (new)
│   ├── services/learning-api.service.ts             (new, @Service)
│   ├── services/speech.service.ts                   (new, @Service)
│   └── store/lesson-player.store.ts + .spec.ts      (new, LessonPlayerStore)
└── features/learning/
    ├── learning-catalog.component.{ts,html,scss}    (new)
    ├── lesson-player.component.{ts,html,scss}       (new)
    └── components/
        ├── lucide-icon.component.ts                 (new: standalone inline-SVG lucide icons)
        ├── speak-button.component.ts                (new: speaker + 0.8x slow control)
        ├── theory-cards.component.{ts,html,scss}    (new: Stage A flashcards)
        ├── drag-drop-sentence.component.{ts,html,scss}  (new)
        ├── matching-puzzle.component.{ts,html,scss}     (new)
        ├── guess-the-word.component.{ts,html,scss}      (new)
        ├── feedback-banner.component.{ts,html,scss}     (new)
        └── lesson-summary.component.{ts,html,scss}      (new: Stage C + confetti)
```

**Structure Decision**: One new `features/learning/` folder owns all UI; shared
pieces (models, API service, speech service, store) go in `core/` following the
existing `auth.store.ts` / `lms-api.service.ts` patterns. Grading lives in a new
`internal/service` package (pure functions) because the constitution requires
domain/service separation and lms-core has no service layer yet.

## Call paths

```calls Exercise submission and server-side grading
+ LessonPlayerStore.submitAnswer() **new** @ frontend/src/app/core/store/lesson-player.store.ts
+   LearningApiService.submitAttempt() **new** @ frontend/src/app/core/services/learning-api.service.ts
+   LearningHandler.SubmitAttempt() **new** @ backend/lms-core/internal/transport/learning_handler.go
+   service.Grade() **new** @ backend/lms-core/internal/service/grading.go
+   LearningStore.RecordSubmission() **new** @ backend/lms-core/internal/store/learning_store.go
```

```calls Authenticated /api/learning/* reachability
+ LearningApiService.getUnits() **new** @ frontend/src/app/core/services/learning-api.service.ts
+   mux.Handle("/api/learning/") @ backend/gateway-auth/internal/transport/router.go:31
    authInterceptor @ frontend/src/app/core/interceptors/auth.interceptor.ts:23
    TrustedGatewayMiddleware @ backend/lms-core/internal/transport/middleware.go:27
```
note: the gateway reuses the existing `lmsProxy` instance; no path rewriting happens anywhere.

```calls A1 catalog with persisted progress
+ LearningCatalogComponent.ngOnInit() **new** @ frontend/src/app/features/learning/learning-catalog.component.ts
+   LearningApiService.getUnits() **new** @ frontend/src/app/core/services/learning-api.service.ts
+   LearningHandler.ListUnits() **new** @ backend/lms-core/internal/transport/learning_handler.go
+   LearningStore.LoadUnitsWithProgress() **new** @ backend/lms-core/internal/store/learning_store.go
```

## States

```states Lesson player step lifecycle
Theory: Flashcards browsed; practice locked until started. (start) shows player
Practice: One exercise at a time, index advancing. shows player
Feedback: Panel up after each submission, explaining why. shows player
Summary: Celebration with accuracy, XP, best streak. (final) shows player
Theory -> Practice: start practice (proposed)
Practice -> Feedback: submit answer (proposed)
Feedback -> Practice: continue to next exercise (proposed)
Feedback -> Summary: last exercise submitted (proposed)
grid:
Theory | Practice | Feedback | Summary
```

```states Student lesson progress (persisted)
None: No progress row yet. (start)
InProgress: Submissions exist, lesson not completed.
Completed: COMPLETED status, XP awarded once. (final)
None -> InProgress: first submission (proposed)
InProgress -> Completed: complete lesson (proposed)
grid:
None | InProgress | Completed
```
note: completing an already-Completed lesson is an idempotent no-op; XP is never re-awarded.

## Screens

```screen catalog A1 learning catalog
title: A1 Learning — Unit 1 Subject Pronouns
list: Lesson 1 Singular Pronouns | Lesson 2 Plural Pronouns & Review
row:
  chip: completed status with score (new) (1)
  button: Start lesson (new) (2)
```
1: **Status.** Completion and score come from the server, so they survive reload.
2: **Navigation.** Opens the lazy lesson-player route for that lesson.

```screen player Lesson player (three stages)
title: Lesson player
row:
  text: stage indicator theory / practice / summary (new) (1)
list: flashcards | exercise game | feedback banner | summary celebration
row:
  button: speaker and slower 0.8x (new) (2)
  button: Hint (new) (3)
```
1: **Stage.** Only one stage renders at a time; progress percentage is computed.
2: **Speech.** Every pronoun, sentence, and feedback text is speakable in en-US.
3: **Hints.** Guess-the-word reveals first letter, then the grammar tip.

## Constitution Check

| Principle | Assessment |
|---|---|
| I. Full-Stack Vertical Slices | PASS — one slice ships migration + seed + API + UI together, demoable end to end. |
| II. Angular 22 Frontend Standards | JUSTIFIED VIOLATION (one item) — standalone-only, new control flow, signals, CDK drag-drop, Tailwind + Material all PASS; `lucide-angular` as installed cannot satisfy the no-NgModule rule. See Complexity Tracking. |
| III. Scaffolded Micro-Learning Flow | PASS — theory → guided practice → explanatory feedback (server-supplied, every answer) → summary with XP; `speechSynthesis` en-US with 0.8x slow option. |
| IV. Code Quality, Accessibility & Testing | PASS — strict TS (no `any`), keyboard/touch on all three games, service layer for grading, backend endpoint tests + frontend store/game tests. |
| Technology Stack & Architecture Constraints | PASS with a recorded deviation — gateway trust boundary preserved (one new authenticated route); table names follow the request's pinned schema, not the docs/plan `courses`/`exercise_attempts` sketch (Complexity Tracking). |

### Complexity Tracking

| Violation | Why needed | Simpler alternative rejected |
|---|---|---|
| Not using `lucide-angular` components directly | Installed `lucide-angular@1.0.0` is NgModule-based (`LucideAngularModule.pick()`), peers `@angular/core 13–21`, and its icon components are not standalone — unusable under Angular 22 standalone-only, which the same constitution mandates. | `LucideAngularModule` import (prohibited); `mat-icon` alone (not lucide); upgrading the package (change-level rule: no new dependencies, and no verified Angular 22-compatible release offline). Resolution: a small standalone `LucideIconComponent` rendering inline lucide SVG path data for the handful of icons used, keeping lucide's visual language. |
| Schema names differ from constitution §Technology-Stack (`courses`, `exercise_attempts`) | The request pins `units`/`lessons`/`exercises`/`student_lesson_progress`/`exercise_submissions` and lists `courses` as a non-goal; the request is the current governance intent. | Adding a `courses` table now (unrequested scope); silently renaming the request's tables (breaks pinned contract). |

## Phase 0 & Phase 1

Research decisions are recorded in `research.md`. Data model in
`data-model.md`; API and UI contracts in `contracts/`.