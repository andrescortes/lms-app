# API & Schema Contract — CEFR A1 Learning Module (Unit 1 Subject Pronouns)

Contract for consumers (frontend `LearningApiService`, gateway proxy config) and
integration tests. All identifiers marked **[pinned]** are copied verbatim from
the spec's Verbatim Constraints and MUST NOT be renamed.

## Hosting & auth boundary

- Paths are served by `lms-core` under the literal prefix `/api/learning/`.
- `gateway-auth` exposes them via one authenticated proxy route
  (`mux.Handle("/api/learning/", requireAuth(lmsProxy))`); no path rewriting.
- All endpoints sit behind the existing gateway authentication boundary: the
  student identity is taken from the verified session (`X-User-*` trusted
  headers) only, never from the request body or query.
- JSON casing for every new learning endpoint is camelCase.
- Exercise types **[pinned]**: `drag_drop_sentence`, `matching_puzzle`,
  `guess_the_word`, `multiple_choice` (`multiple_choice` is the fallback type).

## Endpoints **[pinned]**

### 1. `GET /api/learning/units?level=A1`

Returns A1 units with their lessons in order and the requesting student's
completion status per lesson.

- Query `level`: optional; validated against A1–C2, `400` on invalid value;
  defaults to the trusted user's level. Filters the catalog only.
- `200`: units list; each unit has `id`, `cefrLevel`, `orderIndex`, `title`,
  `description`, and `lessons[]` with `id`, `orderIndex`, `title`,
  `xpReward`, `completed` (boolean), `score` (nullable).
- Errors: `400` invalid level, `401` unauthenticated, `403` non-student role.

### 2. `GET /api/learning/lessons/{lessonId}`

Returns the lesson's theory content and its exercises in order, with answer
keys and grading data stripped from the response.

- `200`: `{ id, title, xpReward, theoryCards[], exercises[] }`
  - theory card: `pronoun`, `spanish`, `rule`, `example`
  - exercise: `id`, `orderIndex`, `type`, `prompt`, `payload` (type-specific,
    without answer keys), `points` — no `explanation`, no correct answers.
- Errors: `404` unknown lesson, `401`/`403` auth boundary.

### 3. `POST /api/learning/exercises/{exerciseId}/submit`

Validates the student's answer server-side, persists the submission (one graded
submission per student per exercise), and returns the graded result.

- Request envelope (single JSON object, 1 MiB max):
  `{ "answer": <per-type payload> }` — unknown envelope fields rejected;
  per-type answer shape validated by the grader.
- Per-type `answer` payloads:
  - `drag_drop_sentence`: word/slot ordering (`slots: string[]` of chip ids).
  - `matching_puzzle`: full pair set (`pairs: { clue, pronoun }[]`).
  - `guess_the_word`: case-insensitive word string.
  - `multiple_choice`: selected option.
- Response **[pinned]** fields: `correct`, `explanation`, `correctAnswer`,
  `pointsEarned`.
  - `correct`: boolean.
  - `explanation`: non-empty grammar explanation, returned on every submission
    (right or wrong).
  - `correctAnswer`: revealed to the student (always present; most useful when
    incorrect).
  - `pointsEarned`: seeded points (10 per exercise) or 0.
- Errors: `400` malformed payload (validation error, not persisted as graded),
  `404` unknown exercise, `409` duplicate submission (first graded result
  stands; progress is not double-counted), `401`/`403` auth boundary.

### 4. `POST /api/learning/lessons/{lessonId}/complete`

Marks the lesson COMPLETED for the student, computes total XP, and returns the
updated progress summary. Idempotent: re-completing is a `200` no-op; XP is
never awarded twice.

- `200` progress summary: `{ lessonId, status, score, xpEarned, completedAt }`
  where `status` is `IN_PROGRESS | COMPLETED`.
- XP math: sum of `pointsEarned` from correct exercises plus the lesson's
  `xp_reward`, awarded once on the first transition to COMPLETED.
- Errors: `404` unknown lesson, `401`/`403` auth boundary.

## Database schema contract **[pinned]**

Forward-only migrations; existing migrations are immutable.

- Tables: `units`, `lessons`, `exercises`, `student_lesson_progress`,
  `exercise_submissions`
- `units` columns: `cefr_level`, `order_index`, `title`, `description`
- `lessons` columns: `unit_id`, `order_index`, `title`, `theory_content_json`,
  `xp_reward`
- `exercises` columns: `lesson_id`, `order_index`, `type`, `prompt`,
  `payload_json`, `explanation`, `points`
- `student_lesson_progress` columns: `user_id`, `lesson_id`, `status`,
  `score`, `xp_earned`, `completed_at`, with `UNIQUE(user_id, lesson_id)`
- `exercise_submissions` rows: keyed by `user_id`, `lesson_id`, plus the
  exercise reference, the submitted payload, correctness, points earned, and
  timestamp (append-only; insert never update/delete; exact field names
  settled in `data-model.md`)
- `user_id` columns are plain TEXT with no foreign key (users live in
  gateway-auth's separate SQLite DB). Content rows use stable TEXT slug ids
  from the seed (`a1-u1`, `a1-u1-l1`, `a1-u1-l1-e1`, …).
