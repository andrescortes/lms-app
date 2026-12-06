# Plan — A1 English: Vertical Slices

CEFR-based LMS MVP. Each slice is a **vertical increment** (backend + frontend together) and ends with something demoable and deployable. If a later slice slips, earlier slices still ship.

## Status

| Slice | Scope | Status |
|---|---|---|
| 0 | First-run guided onboarding + placement quiz | ⬜ Pending |
| 1 | Course catalog + learning path (backend + dashboard) | ✅ Done (`6f018a2` backend, `9f61855` frontend) |
| 2 | Lesson player + first exercise | ⬜ Pending |
| 3 | Progress, streaks & badges | ⬜ Pending |
| 4 | Full A1 content + exercise variety | ⬜ Pending |
| 5 | Polish & deploy | ⬜ Pending |

**Refinements agreed after this doc was first written:** add Slice 0 (onboarding + placement mini-quiz that sets CEFR level), light gamification (streak derived from attempts + 3 badges), fun feedback (praise messages, retries allowed), journey-path UI instead of card grid. These refinements take precedence where they differ from the original slice descriptions below.

**Scope decisions (confirmed):**

- Hierarchy: `Units → Lessons → Exercises`
- Progress tracking (lesson completion + unlocking) is included
- Grading is **server-side** (answers never leave the backend)
- Multi-language ready: `courses` table has a `language` column; only English A1 is seeded for now

---

## Slice 1 — Course catalog end-to-end

**Goal:** student sees "English A1" with its units on the dashboard, animated.

### Backend

- Migration `002_curriculum.sql`: `courses`, `units`, `lessons` tables (+ FKs, indexes)

  ```sql
  courses (id TEXT PK, code, title, description, language, cefr_level, created_at)
  units   (id TEXT PK, course_id FK, title, description, order_index, created_at)
  lessons (id TEXT PK, unit_id FK, title, lesson_type, content_json, order_index)
  ```

- Models (`internal/model/course.go`), `CourseStoreInterface` + store impl (`internal/store/course_store.go`)
- Endpoints (behind `TrustedGatewayMiddleware`, reusing `response.go` helpers):
  - `GET /api/lms/courses` — courses for the user's CEFR level
  - `GET /api/lms/courses/{code}` — course detail: units list
- Seed migration `003_seed_a1_english.sql`: **Unit 1 only** (Greetings & Introductions, 4 lessons). Full seed comes in Slice 4.
- Tests: store + handler + integration (existing pattern: temp SQLite, mocked store interface, real-router integration)

### Frontend

- Extend `core/models/lms.model.ts` (Course/Unit types) and `core/services/lms-api.service.ts`
- Dashboard: course → units rendering (replaces/augments the current levels view)
- UX/animations: staggered card entrance on load, hover lift on unit cards, route enter/leave transition, Tailwind transitions. Respect `prefers-reduced-motion`.

---

## Slice 2 — Lesson player + first exercise

**Goal:** open a lesson, answer a multiple-choice exercise, get instant server-graded feedback.

### Backend

- Migration `004_exercises.sql`: `exercises`, `exercise_attempts`

  ```sql
  exercises         (id TEXT PK, lesson_id FK, type, prompt, options_json, answer_json, order_index)
  exercise_attempts  (id, user_id, exercise_id, answer_json, is_correct, attempted_at)  -- append-only
  ```

- Grading: `internal/service/grading.go` — pure function, unit-tested (case-insensitive `fill_blank` handling from the start)
- Endpoints:
  - `GET /api/lms/lessons/{id}` — lesson content + exercises with answers **stripped**
  - `POST /api/lms/exercises/{id}/attempts` — server-side grading → `{correct, feedback}`
- Unit 1 seed gains exercises (~15 multiple-choice)

### Frontend

- Lazy `features/lesson/` route: lesson view + exercise card component
- UX/animations: answer-select micro-interaction, animated correct (pulse/green sweep) vs incorrect (shake), score counter tween, one-question-at-a-time card transitions
- Accessibility: focus management between questions, ARIA live region for feedback

---

## Slice 3 — Progress, completion & unlock

**Goal:** completing a lesson persists, next lesson unlocks, progress visible everywhere.

### Backend

- Migration `005_progress.sql`: `user_lesson_progress`

  ```sql
  user_lesson_progress (user_id, lesson_id, status, completed_at, score, attempts_count)  -- PK (user_id, lesson_id)
  ```

- `PUT /api/lms/lessons/{id}/complete`
- Progress merged into course/unit/lesson GET responses (`completed`, `score`, `attempts_count`)
- Unlock rule: lesson N+1 unlocked when N completed; unit gated by course order (consistent with existing CEFR rank logic)

### Frontend

- `core/store/progress.store.ts` with signals
- Animated progress bar per unit + completion ring on dashboard
- Checkmark "pop" animation on completion; smooth auto-advance to next lesson

---

## Slice 4 — Full A1 content + exercise variety

**Goal:** all 6 A1 units seeded and playable.

### Backend

- Complete `003_seed_a1_english.sql` — 6 units × 4–5 lessons (~100 lessons):
  1. **Greetings & Introductions** — alphabet, verb *to be*, personal info
  2. **Numbers, Days & Dates**
  3. **Family & People**
  4. **Daily Routine** — present simple
  5. **Food & Drinks** — articles, countables
  6. **Places & Directions** — *there is/there are*, prepositions
- Exercise types `fill_blank` and `word_order` fully wired through grading

### Frontend

- Dedicated exercise components per type:
  - type-in input with inline validation (`fill_blank`)
  - tap-to-place / drag with snap animation (`word_order`)
- Content QA pass: all units browsable end-to-end

---

## Slice 5 — Polish & deploy

**Goal:** production-ready MVP.

- Loading skeletons, empty/error states, offline-tolerant UX (mobile-first — runs on a phone)
- Full a11y audit (AXE / WCAG AA per `frontend/AGENTS.md`), `prefers-reduced-motion` coverage for every animation
- Bundle budget check (500 kB initial warning threshold)
- `develop` branch → CI/CD deploys all three artifacts (frontend, gateway-auth, lms-core)

---

## Animation approach

- **Prefer CSS/Tailwind transitions + keyframes** over `@angular/animations` JS: lighter bundle (500 kB budget), hardware-accelerated, and matches Angular's future direction.
- Route transitions via a wrapper component with enter/leave CSS classes.
- Three animation families only, to stay consistent:
  1. **Entrance** — stagger / fade-up
  2. **Feedback** — correct/incorrect micro-interactions
  3. **Progress** — bars, counters, rings
- Everything wrapped so `prefers-reduced-motion: reduce` disables motion (WCAG requirement).

## Order rationale

Each slice is independently deployable. Content authoring (the slowest part) is isolated to Slice 1-lite (one unit) and Slice 4 so it never blocks API/frontend work.