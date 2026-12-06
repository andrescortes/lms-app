# Data Model: CEFR A1 Learning Module — Unit 1 Subject Pronouns

Entities, fields, relationships, validation rules, and state transitions for the
learning module. Derived from `spec.md` (Key Entities, Requirements, Edge Cases,
Verbatim Constraints), `plan.md`, and `research.md` (decisions 3, 4, 8, 9, 16).

## Overview

Five new tables are created in lms-core's SQLite database by two new
forward-only migrations:

- `002_learning_schema.sql` — the five tables below.
- `003_seed_a1_unit1.sql` — seed content (1 unit, 2 lessons, 12 exercises),
  `INSERT OR IGNORE` so re-running is safe.

Existing migrations are immutable; no existing table is altered.

Two existing entities are referenced but not reshaped:

- **User** *(existing, gateway-auth DB)* — the authenticated student. Reshaped
  usage only: users now own progress and submission rows. No schema change; no
  foreign key is created (see "Identity & keys" below).
- **CEFRLevel** *(existing, lms-core DB, `cefr_levels.code`)* — A1–C2 reference
  data used to validate the `units.cefr_level` value and the `?level=` query
  parameter. Not reshaped.

### Identity & keys (research decision 3)

- All content rows (`units`, `lessons`, `exercises`) use stable TEXT slug
  primary keys assigned by the seed migration: `a1-u1`, `a1-u1-l1`,
  `a1-u1-l1-e1`, … matching the `cefr_levels.code` TEXT-PK precedent and
  remaining stable across re-seeds.
- `user_id` columns are plain TEXT with **no foreign key**: users live in
  gateway-auth's separate SQLite database while lms-core runs with
  `foreign_keys(ON)`. The value always comes from the trusted `X-User-*`
  session headers (FR-009), never from a request body.
- Foreign keys are used only within the new content tables
  (`lessons.unit_id → units.id`, `exercises.lesson_id → lessons.id`,
  `student_lesson_progress.lesson_id → lessons.id`,
  `exercise_submissions.lesson_id/exercise_id → lessons/exercises`).

---

## Entities

### 1. Unit

A CEFR-level course grouping. New in this feature.

| Column | Type | Nullable | Notes |
|---|---|---|---|
| `id` | TEXT | NO | PK. Seed slug (e.g. `a1-u1`). |
| `cefr_level` | TEXT | NO | CEFR code (A1–C2); must match a seeded `cefr_levels.code`. Seed: `A1`. |
| `order_index` | INTEGER | NO | Display order within the level. |
| `title` | TEXT | NO | Seed: `Subject Pronouns` (verbatim pinned). |
| `description` | TEXT | NO | Short catalog blurb. |

- **Relationships**: one Unit has many Lessons.
- **Validation**: `cefr_level` validated against A1–C2 reference data
  (invalid `?level=` query value → 400, research decision 7).

### 2. Lesson

An ordered teaching step within a unit. New.

| Column | Type | Nullable | Notes |
|---|---|---|---|
| `id` | TEXT | NO | PK. Seed slug (e.g. `a1-u1-l1`). |
| `unit_id` | TEXT | NO | FK → `units.id`. |
| `order_index` | INTEGER | NO | Display order within the unit. |
| `title` | TEXT | NO | Seed: `Singular Pronouns (I, You, He, She, It)` and `Plural Pronouns & Review (We, You, They)` (verbatim pinned). |
| `theory_content_json` | TEXT (JSON) | NO | Structured flashcard array — schema below. |
| `xp_reward` | INTEGER | NO | XP awarded once on completion. Seed: 50 (Lesson 1), 75 (Lesson 2). |

**`theory_content_json` shape** (research decision 16) — JSON array of cards,
one per pronoun, ordered:

```json
[
  {
    "pronoun": "She",
    "spanish": "Ella",
    "rule": "Use 'She' for one female person.",
    "example": "She is my sister."
  }
]
```

Each card carries exactly the four fields `pronoun`, `spanish`, `rule`,
`example` (FR-003/FR-014). The `spanish` gloss is what the translation toggle
shows/hides client-side; it is stored, not derived.

- **Relationships**: many Lessons belong to one Unit; one Lesson has many
  Exercises (ordered).
- **Validation**: `GET /api/learning/lessons/{lessonId}` returns theory content
  and exercises but strips answer keys and grading data (FR-005) — stripping is
  a response-shaping rule, not a storage rule; answer keys live only in
  `exercises.payload_json`/`explanation`.

### 3. Exercise

A single graded task within a lesson. New.

| Column | Type | Nullable | Notes |
|---|---|---|---|
| `id` | TEXT | NO | PK. Seed slug (e.g. `a1-u1-l1-e1`). |
| `lesson_id` | TEXT | NO | FK → `lessons.id`. |
| `order_index` | INTEGER | NO | Seeded play order; exercises are served strictly in this order (FR-003). |
| `type` | TEXT | NO | One of the four pinned types (below). |
| `prompt` | TEXT | NO | Student-facing instruction/clue. |
| `payload_json` | TEXT (JSON) | NO | Per-type content **including the answer key** — never sent to the browser. |
| `explanation` | TEXT | NO | Grammar explanation returned on every submission, right or wrong (SC-002). |
| `points` | INTEGER | NO | Points awarded for a correct answer. Seed: 10 per exercise. |

**Exercise types** (verbatim pinned, FR-002):

| Type | Role |
|---|---|
| `drag_drop_sentence` | Primary game (sentence building / noun→pronoun replacement). |
| `matching_puzzle` | Primary game (clue ↔ pronoun pairing). |
| `guess_the_word` | Primary game (letter-slot puzzle with hints). |
| `multiple_choice` | Fallback only: grading + minimal UI exist; no seeded lesson uses it as primary content (spec Assumptions). |

**`payload_json` shapes by type** (research decisions 8, 16). The submit
request carries an `answer` of the matching shape; the grader validates it and
returns 400 on mismatch — a malformed payload is never persisted as graded
(Edge Cases):

- `drag_drop_sentence`:
  ```json
  { "words": ["She", "is", "my", "sister"], "slots": 4, "correctOrder": ["She", "is", "my", "sister"] }
  ```
  Word bank plus ordered slots; grading compares the submitted ordered word
  array against the target order exactly (FR-007: word/slot ordering).
- `matching_puzzle`:
  ```json
  { "pairs": [ { "clue": "Maria", "pronoun": "She" }, { "clue": "The dog", "pronoun": "It" }, { "clue": "Carlos and I", "pronoun": "We" } ] }
  ```
  Grading requires full pair correctness (FR-007). Clue examples above are the
  pinned seed clues.
- `guess_the_word`:
  ```json
  { "targetWord": "HE", "clue": "___ is my brother (Carlos)", "hintFirst": "H", "hintTip": "Used for a male." }
  ```
  Grading is a case-insensitive word match (FR-007). Hints are progressive and
  capped at the two seeded levels: hint 1 = first letter, hint 2 = grammar tip;
  nothing beyond is ever revealed (spec Assumptions, Edge Cases).
- `multiple_choice`:
  ```json
  { "options": ["He", "She", "It", "We"], "correctIndex": 0 }
  ```
  Grading validates the selected option index (FR-007: option selection).

- **Relationships**: many Exercises belong to one Lesson.
- **Validation (seed invariants, Edge Cases)**: every seeded exercise MUST have
  at least one valid answer the grader accepts; graders are case-insensitive
  where the exercise allows it (fill-in style answers).

### 4. StudentLessonProgress

One row per student per lesson; the persisted source of truth for the catalog
and summary screens (SC-003: progress survives reload with no client state).
New.

| Column | Type | Nullable | Notes |
|---|---|---|---|
| `user_id` | TEXT | NO | Student identity from the trusted session. No FK (separate DB). |
| `lesson_id` | TEXT | NO | FK → `lessons.id`. |
| `status` | TEXT | NO | `IN_PROGRESS` or `COMPLETED` (only two persisted values; see state transitions). |
| `score` | INTEGER | NO | Points accumulated from this student's graded submissions for the lesson. |
| `xp_earned` | INTEGER | NO | XP awarded so far; equals the lesson's `xp_reward` only after COMPLETED. |
| `completed_at` | TEXT (ISO-8601) | YES | Set once, on the first transition to COMPLETED. NULL while IN_PROGRESS. |

- **Constraints**: `UNIQUE(user_id, lesson_id)` — one row per student per
  lesson (research decision 3); completion upserts with
  `INSERT … ON CONFLICT(user_id, lesson_id) DO UPDATE` inside a transaction
  (research decision 9).
- **Validation / invariants**:
  - XP is awarded exactly once per student per lesson: the upsert grants
    `xp_reward` and sets `completed_at` only on the first transition to
    COMPLETED; re-completing a COMPLETED lesson is an idempotent no-op that
    returns the current summary with 200 and never re-awards XP (FR-008, Edge
    Cases).
  - Abandonment is safe: submissions already made persist, the row stays
    IN_PROGRESS, and returning shows prior progress (Edge Cases).
  - `score` is never double-counted on duplicate submits (Edge Cases): only the
    first graded submission per exercise counts (see ExerciseSubmission).

### 5. ExerciseSubmission

Append-only record of one graded answer (insert-only; never updated or
deleted — research decision 9). New. Exact field names settled here.

| Column | Type | Nullable | Notes |
|---|---|---|---|
| `id` | INTEGER | NO | PK, autoincrement. |
| `user_id` | TEXT | NO | From the trusted session; no FK. |
| `lesson_id` | TEXT | NO | FK → `lessons.id`; denormalized so a lesson's history is queryable without joining exercises. |
| `exercise_id` | TEXT | NO | FK → `exercises.id`; the exercise reference. |
| `answer_json` | TEXT (JSON) | NO | The submitted answer payload in the exercise type's shape (validates as a JSON object ≤ 1 MiB per the `decodeJSON` bound, research decision 8). |
| `correct` | INTEGER (bool) | NO | Grader verdict: 1 correct, 0 incorrect. |
| `points_earned` | INTEGER | NO | Seeded `points` if correct, else 0. |
| `submitted_at` | TEXT (ISO-8601) | NO | Grading timestamp. |

- **Constraints**: `UNIQUE(user_id, exercise_id)` — enforces the one-graded-
  submission policy at the storage layer (spec Assumptions: duplicate submit →
  409 conflict; the append-only table keeps history but progress counts the
  first).
- **Validation**:
  - A submission is written only after successful server-side grading
    (FR-006/FR-007); malformed payloads are rejected with a validation error
    (400) and not persisted.
  - The submit response is `{ correct, explanation, correctAnswer,
    pointsEarned }` (verbatim pinned). `explanation` comes from the exercise
    row; `correctAnswer` is derived from `payload_json` and returned to the
    student after submission (revealed on wrong answers per Edge Cases; the
    key is never exposed before submission — FR-005).
  - XP math: total lesson XP = sum of `points_earned` across the lesson's
    exercises + `lessons.xp_reward` awarded once on completion (spec
    Assumptions); the complete endpoint returns the total.

---

## Relationships

```
CEFRLevel (existing) 1 ─ ─ N Unit            (cefr_level ∈ A1–C2 reference data)
Unit            1 ─ ─ N Lesson               (lessons.unit_id → units.id)
Lesson          1 ─ ─ N Exercise             (exercises.lesson_id → lessons.id)
User (existing) 1 ─ ─ N StudentLessonProgress (user_id, TEXT, no FK; UNIQUE(user_id, lesson_id))
User (existing) 1 ─ ─ N ExerciseSubmission    (user_id, TEXT, no FK; UNIQUE(user_id, exercise_id))
Lesson          1 ─ ─ N StudentLessonProgress (lesson_id → lessons.id)
Exercise        1 ─ ─ N ExerciseSubmission    (exercise_id → lessons/exercises; submissions also carry lesson_id)
```

Seed cardinality: 1 Unit → 2 Lessons → 12 Exercises (Lesson 1: 2
`drag_drop_sentence` + 2 `matching_puzzle` + 2 `guess_the_word`; Lesson 2: six
mixed exercises including singular review — FR-003).

---

## State transitions

### StudentLessonProgress (persisted)

```
None ──(first submission)──▶ IN_PROGRESS ──(POST lessons/{id}/complete)──▶ COMPLETED
```

- **None**: no progress row exists yet.
- **IN_PROGRESS**: created (or score updated) by the first submission;
  submissions accumulate, lesson is not complete.
- **COMPLETED** (final): set by the complete endpoint inside a transaction;
  XP awarded once, `completed_at` stamped. Idempotent: completing an
  already-COMPLETED lesson is a no-op returning the current summary — no
  second XP, no state change (plan States; FR-008).

### ExerciseSubmission per-exercise lifecycle (enforced by policy, not columns)

- **Ungraded**: no row for (user, exercise).
- **Graded**: exactly one row exists after the first successful submission.
  Further submissions for the same (user, exercise) return 409; the first
  graded result stands and is not double-counted (Edge Cases).

### Lesson player step (client-side only, `LessonPlayerStore` — FR-012)

Not persisted; tracked in the store as current step:

```
theory ──(start practice)──▶ practice ──(submit answer)──▶ feedback ──(continue)──▶ practice | summary
```

`theory | practice | summary` are the pinned lesson steps; feedback is a panel
within the practice stage. The store also tracks current exercise index,
streak counter (consecutive correct answers; best streak is display-only and
never persisted), hints used, XP earned, and computed progress percentage
(FR-012; spec Assumptions on streak).

---

## Seed content summary (migration `003_seed_a1_unit1.sql`)

- Unit `a1-u1` — level `A1`, title `Subject Pronouns`.
- Lesson `a1-u1-l1` — `Singular Pronouns (I, You, He, She, It)`,
  `xp_reward` 50; theory cards for I, You, He, She, It (pronoun / Spanish
  gloss / rule / example); 6 exercises in seeded order: 2
  `drag_drop_sentence`, 2 `matching_puzzle`, 2 `guess_the_word`, 10 points
  each.
- Lesson `a1-u1-l2` — `Plural Pronouns & Review (We, You, They)`,
  `xp_reward` 75; theory cards for We, You (plural), They; 6 mixed
  exercises including review of the singular pronouns.
- Pinned clue examples authored at A1: `Maria`→`She`, `The dog`→`It`,
  `Carlos and I`→`We`; `___ is my brother (Carlos)` (guess-the-word).
- All inserts use `INSERT OR IGNORE`; content IDs are fixed slugs so the seed
  is idempotent and stable.

## What this data model deliberately does not contain

- No `courses` table and no `user_lesson_progress` / `exercise_attempts`
  tables (spec Non-goals; the pinned schema replaces the earlier docs/plan
  sketch — research decision 15).
- No streak, hint-usage, or best-streak columns (client-side display only).
- No answer-key columns outside `exercises.payload_json`, and no API surface
  that exposes them before grading (FR-005, Non-goals).
- No lesson-unlocking rules, leaderboards, or multi-level content (Non-goals).