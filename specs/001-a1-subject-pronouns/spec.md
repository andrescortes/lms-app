# Feature Specification: CEFR A1 Learning Module — Unit 1 Subject Pronouns

A fullstack vertical slice: database schema and seed content, backend learning
API, and an interactive pedagogical Angular 22 UI. Students at CEFR A1 learn
English subject pronouns (I, You, He, She, It, We, They) through a
scaffolded flow of visual theory, guided interactive practice, immediate
explanatory feedback, and a celebration summary with XP.

## User Scenarios & Testing

### User Story 1 - Play a full pronoun lesson end to end (Priority: P1)

María is an A1 beginner. She opens the A1 learning area, picks Lesson 1
"Singular Pronouns (I, You, He, She, It)", studies flashcard-style theory
cards for each pronoun (with its Spanish meaning and an example sentence she
can hear), then works through six interactive exercises. After every answer
she immediately sees whether it was right or wrong, why, and hears the
correct sentence. When she finishes, a celebration screen shows her accuracy,
XP earned, and a button to continue to Lesson 2.

**Why this priority**: This is the MVP slice — without a playable, server-graded
lesson there is no product. Everything else is content or polish around it.

**Independent Test**: Sign in, open Lesson 1, complete theory and all six
exercises, reach the summary screen. The lesson is playable and gradeable with
only this story shipped.

**Acceptance Scenarios**:

1. **Given** a signed-in student, **when** she opens Lesson 1, **then** she
   sees the theory stage first, with one card per pronoun showing the pronoun,
   its Spanish meaning (togglable), a usage rule, an example sentence, and an
   audio playback control.
2. **Given** the theory stage finished, **when** she starts practice, **then**
   exercises appear one at a time in seeded order, each rendered as its
   interactive game (drag-and-drop sentence, matching puzzle, or guess-the-word).
3. **Given** she submits an answer, **when** the server grades it, **then** a
   feedback panel slides up (green when correct, amber when incorrect) showing
   the server's grammar explanation, a pronunciation button, and a Continue
   button. Every feedback, right or wrong, explains why.
4. **Given** all six exercises answered, **when** she finishes, **then** the
   lesson is marked completed, total XP is awarded, and the summary shows
   accuracy percentage, XP earned, and her best streak, with a button to the
   next lesson.
5. **Given** she answers incorrectly, **when** feedback shows, **then** the
   correct answer is revealed to her so she can learn from the mistake.

### User Story 2 - See the A1 curriculum with my progress (Priority: P1)

María opens the learning area and sees Unit 1 "Subject Pronouns" for level A1
with its two lessons, each showing whether she has completed it and her score.
The list refreshes from the server so progress survives reloads.

**Why this priority**: Without the catalog view there is no entry point to the
lesson; it is the navigation half of the MVP slice.

**Independent Test**: Sign in, request the A1 units view, and confirm Unit 1
lists both lessons with completion status; complete a lesson and reload to see
the status change.

**Acceptance Scenarios**:

1. **Given** a signed-in student at level A1, **when** she views the A1
   learning catalog, **then** she sees Unit 1 with its lessons in order and
   her completion status per lesson.
2. **Given** she completed Lesson 1 in an earlier session, **when** she reloads
   the catalog, **then** Lesson 1 shows as completed with its score.

### User Story 3 - Practice plural pronouns in Lesson 2 (Priority: P2)

María continues to Lesson 2 "Plural Pronouns & Review (We, You, They)". The
same engine serves it: theory cards for the plural pronouns plus six mixed
interactive exercises, including review of the singular pronouns.

**Why this priority**: Proves the feature is content-driven (seed data, not
hardcoded UI) and delivers the second seeded lesson the request requires.

**Independent Test**: Complete Lesson 1, take the next-lesson button, play
Lesson 2's theory and six exercises to its summary.

**Acceptance Scenarios**:

1. **Given** Lesson 1 completed, **when** she opens Lesson 2, **then** theory
   cards cover We, You (plural), and They with Spanish meanings, rules, and
   audio.
2. **Given** Lesson 2's exercises, **when** she practices, **then** the six
   seeded exercises (mix of the three interactive types) are served in order
   and graded exactly as in Lesson 1.

### User Story 4 - Hear pronunciation at a slower speed (Priority: P2)

María is a beginner and needs to hear words. Every pronoun, example sentence,
and answer feedback offers a speaker control that reads the text in English
(US voice). A slower-speed control (0.8x rate) makes it easier to follow.

**Why this priority**: Pronunciation audio is required by the request and by
the project constitution's pedagogical principle, but the lesson remains
playable without it.

**Independent Test**: On any theory card or feedback panel, tap the speaker and
confirm speech plays in en-US; tap the slow control and confirm the slower
rate.

**Acceptance Scenarios**:

1. **Given** a theory card or feedback panel with text, **when** she taps the
   speaker icon, **then** the browser speaks the text with an en-US voice.
2. **Given** she enabled the slower rate, **when** any item is played, **then**
   playback uses the 0.8x rate.
3. **Given** a browser without speech support, **when** the lesson loads,
   **then** speaker controls are hidden or disabled and nothing breaks.

### User Story 5 - Play with keyboard or touch only (Priority: P2)

María uses a phone. Every exercise works without a mouse: drag-and-drop tasks
can also be completed by tapping a word chip then tapping a slot; matching
tiles pair by tap; the letter puzzle uses on-screen letter tiles. Focus moves
predictably and feedback is announced to screen readers.

**Why this priority**: Required by the constitution (accessible keyboard/touch
on all games) and by the phone-based runtime, but does not block the happy
path.

**Independent Test**: Complete all three exercise types using keyboard only
and using taps only.

**Acceptance Scenarios**:

1. **Given** a drag-and-drop exercise, **when** she taps a word chip and then
   a slot, **then** the chip is placed in the slot and can be tapped again to
   return to the bank.
2. **Given** a matching puzzle, **when** she taps a clue tile then a pronoun
   tile, **then** a correct pair locks visually and an incorrect pair resets
   with feedback.
3. **Given** the letter puzzle, **when** she uses the on-screen keyboard or
   physical keys, **then** letters fill the slots and the Hint button reveals
   progressive help.
4. **Given** any submission result, **when** feedback appears, **then** it is
   announced through an ARIA live region and focus is moved to the Continue
   control.

## Edge Cases

- **Submitting an answer twice**: the second submission for the same exercise
  is rejected with a clear error; the first graded result stands and progress
  is not double-counted.
- **Completing a lesson twice**: completing an already-COMPLETED lesson is
  idempotent; XP is not awarded twice.
- **Unknown or foreign resources**: requesting a lesson or exercise that does
  not exist returns not-found; the student's identity always comes from the
  verified session, never from the request body.
- **Malformed answer payloads**: a submission whose payload does not match the
  exercise type returns a validation error, not a server crash, and is not
  persisted as graded.
- **Partial lesson abandonment**: leaving mid-lesson persists the submissions
  already made; returning shows prior progress and the lesson is not complete.
- **Speech unavailable**: `speechSynthesis` missing or erroring degrades to
  hidden/disabled speaker controls.
- **Empty/edge seed content**: every seeded exercise must have at least one
  valid answer the grader accepts; graders are case-insensitive where the
  exercise allows it (fill-in style answers).
- **Hints exhausted**: the Hint button in guess-the-word stops offering new
  hints once exhausted; it never reveals the full answer beyond the seeded
  hint levels.

## Requirements

### Functional Requirements

- **FR-001**: The system MUST create, via forward-only migrations, the tables
  `units`, `lessons`, `exercises`, `student_lesson_progress`, and
  `exercise_submissions` with the columns listed in Verbatim Constraints.
- **FR-002**: The system MUST support exactly these exercise types:
  `drag_drop_sentence`, `matching_puzzle`, `guess_the_word`, and
  `multiple_choice` (fallback).
- **FR-003**: The seed data MUST contain CEFR A1 Unit 1 "Subject Pronouns"
  with two lessons: Lesson 1 "Singular Pronouns (I, You, He, She, It)" with
  theory cards (pronoun, Spanish meaning, usage rule, example sentence) and
  six exercises (2 `drag_drop_sentence`, 2 `matching_puzzle`, 2
  `guess_the_word`); Lesson 2 "Plural Pronouns & Review (We, You, They)" with
  theory cards and six mixed exercises.
- **FR-004**: `GET /api/learning/units?level=A1` MUST return the A1 units with
  their lessons in order and the requesting student's completion status per
  lesson, and MUST require an authenticated student.
- **FR-005**: `GET /api/learning/lessons/{lessonId}` MUST return the lesson's
  theory content and its exercises in order, with answer keys and grading
  data stripped from the response.
- **FR-006**: `POST /api/learning/exercises/{exerciseId}/submit` MUST validate
  the student's answer server-side, persist the submission, and return
  `{ correct, explanation, correctAnswer, pointsEarned }`.
- **FR-007**: Server-side validation MUST handle all four exercise types:
  word/slot ordering for `drag_drop_sentence`, full pair correctness for
  `matching_puzzle`, case-insensitive word match for `guess_the_word`, and
  option selection for `multiple_choice`.
- **FR-008**: `POST /api/learning/lessons/{lessonId}/complete` MUST mark the
  lesson COMPLETED for the student, compute total XP, return the updated
  progress summary, and be idempotent.
- **FR-009**: All learning endpoints MUST sit behind the existing gateway
  authentication boundary: the student identity is taken from the verified
  session only.
- **FR-010**: The backend MUST ship unit tests for grading logic across all
  four exercise types and integration tests through the real router for all
  four endpoints, including the duplicate-submit, double-complete, not-found,
  and malformed-payload cases.
- **FR-011**: The frontend MUST add a lazy-loaded, sign-in-protected standalone
  learning feature route that renders the A1 catalog and the lesson player.
- **FR-012**: The frontend MUST provide `LessonPlayerStore` built on
  `@ngrx/signals` tracking: current step (`theory | practice | summary`),
  current exercise index, streak counter, hints used, XP earned, and computed
  progress percentage.
- **FR-013**: The frontend MUST provide `SpeechService` using
  `window.speechSynthesis` with an `en-US` voice, a slower 0.8x rate option,
  and graceful degradation when the API is unavailable.
- **FR-014**: Stage A (theory) MUST render interactive flashcards/slides per
  pronoun with color-coded badges, a Spanish translation toggle, the example
  sentence, and audio playback, and MUST be completable before practice
  starts.
- **FR-015**: `DragDropSentenceComponent` MUST let students build sentences or
  replace nouns with pronouns by dragging word-bank chips into drop slots
  (CDK drag-drop) or by tap-to-place on touch/keyboard.
- **FR-016**: `MatchingPuzzleComponent` MUST let students pair subject clues
  (e.g. "Maria", "The dog", "Carlos and I") with pronoun tiles, with visual
  snap/lock feedback for correct pairs and a reset for incorrect ones.
- **FR-017**: `GuessTheWordComponent` MUST present a letter-slot puzzle with a
  contextual clue, a clickable letter keyboard/tiles, a progressive Hint
  control (first letter, then grammar tip), and an audio cue.
- **FR-018**: After each submission a feedback panel MUST slide up showing the
  server's explanation (green for correct, amber for incorrect), the correct
  answer when wrong, a pronunciation button, and a Continue button.
- **FR-019**: Stage C (summary) MUST fire `canvas-confetti` on lesson
  completion and show accuracy percentage, XP earned, best streak, and a
  continue-to-next-lesson button.
- **FR-020**: The frontend MUST ship unit tests for `LessonPlayerStore` and
  for the answer-building logic of the three game components.
- **FR-021**: All games MUST be fully operable by keyboard and touch, with
  focus management and ARIA live-region feedback announcements; animations
  MUST respect `prefers-reduced-motion`.
- **FR-022**: All new code MUST be strictly typed (no `any`), MUST separate
  domain/service/UI layers, and MUST follow the project constitution's
  frontend standards (standalone components, new control flow, signals).

## Key Entities

- **Unit**: a CEFR-level course grouping; attributes: level code, order,
  title, description. New in this feature.
- **Lesson**: an ordered teaching step within a unit; attributes: unit, order,
  title, theory content (structured cards), XP reward. New.
- **Exercise**: a single graded task within a lesson; attributes: lesson,
  order, type, prompt, answer payload, explanation, points. New.
- **StudentLessonProgress**: one row per student per lesson; attributes:
  status (IN_PROGRESS | COMPLETED), score, XP earned, completion time. New.
- **ExerciseSubmission**: append-only record of one graded answer; attributes:
  student, exercise, submitted answer payload, correctness, points, time. New.
- **User** *(existing)*: the authenticated student; reshaped usage only (they
  now own progress rows), no schema change.
- **CEFRLevel** *(existing)*: A1–C2 reference data; not reshaped.

## Success Criteria

### Measurable Outcomes

- **SC-001**: A signed-in A1 student can complete Lesson 1 end to end
  (theory, 6 graded exercises, summary) in one sitting, with every answer
  graded by the server.
- **SC-002**: 100% of exercise submissions return an explanation string,
  correct or incorrect, and incorrect submissions also return the correct
  answer.
- **SC-003**: After a full page reload, completed lessons and scores display
  from persisted data with no client-side state required.
- **SC-004**: Backend test suites pass, covering grading for all four exercise
  types and all four endpoints including the error cases listed in Edge Cases.
- **SC-005**: Every exercise type can be completed using keyboard only, and
  every feedback announcement is exposed to assistive technology.
- **SC-006**: The production frontend build stays within the existing bundle
  budget (initial bundle at or below the 500 kB warning threshold).

## Non-goals

- Seeding A1 Units 2–6 or any other CEFR level's content.
- The `courses` table / Units→Lessons hierarchy beyond this unit, and the
  `user_lesson_progress` / `exercise_attempts` names from the earlier plan
  doc (this feature's pinned schema replaces them for the learning module).
- Multi-language content beyond the English course with Spanish glosses.
- Lesson unlocking rules, leaderboards, accounts administration, offline
  mode, and deployment/CI changes.
- Grading client-side or any answer-key exposure to the browser.

## Change-level rules

- No new npm dependencies: `canvas-confetti`, `lucide-angular`,
  `@angular/cdk`, `@ngrx/signals`, and Tailwind v4 are already installed.
- No new Go modules; standard library plus the existing SQLite driver only.
- The gateway trust boundary and existing auth flows MUST NOT be weakened;
  gateway changes are limited to routing the new learning paths through the
  existing authenticated proxy.
- Existing migrations are immutable; only new numbered migrations are added.

## Verification plan

1. Run the backend test suites (store with temp SQLite, handler mocks,
   real-router integration) from the repo root and confirm all pass.
2. Run the frontend unit tests (Vitest) for the store and the three game
   components; run the production build and check the bundle budget.
3. Manual pass in the dev proxy: sign in, open the A1 catalog, play Lesson 1
   (each exercise type, correct and incorrect answers), complete it, reload,
   and confirm persisted progress and the summary screen.
4. Keyboard-only and tap-only passes over all three games; screen-reader spot
   check of the feedback live region.

## Assumptions

- **Endpoint hosting**: the request pins `/api/learning/*` paths, but the
  gateway currently proxies only `/api/lms/*` and `/api/auth/*`. Default:
  lms-core serves `/api/learning/*` and gateway-auth gains one new
  authenticated proxy route for `/api/learning/` reusing the existing proxy
  middleware, so the pinned paths work end to end without changing them.
- **Seed content authoring**: exercise wording, Spanish glosses, explanations,
  points (10 per exercise), and lesson XP rewards (50 for Lesson 1, 75 for
  Lesson 2) are authored at A1 level consistent with the request's examples
  ("Maria"→She, "The dog"→It, "Carlos and I"→We).
- **Streak**: tracked client-side in `LessonPlayerStore` (consecutive correct
  answers); the summary shows best streak as the streak-bonus display. No
  extra persisted columns beyond the pinned ones.
- **XP math**: pointsEarned per correct exercise (seeded points), plus the
  lesson's `xp_reward` awarded once on completion; the complete endpoint
  returns the total.
- **Duplicate submit policy**: one graded submission per student per exercise;
  further submissions return a conflict error (the append-only table keeps
  history, but progress counts the first).
- **Guess-the-word hint levels**: hint 1 reveals the first letter, hint 2
  shows the seeded grammar tip; no further hints.
- **Multiple-choice** is implemented as the fallback type only: grading and a
  minimal UI path exist, but no seeded lesson uses it as its primary content.

## Verbatim Constraints

- Tables: `units`, `lessons`, `exercises`, `student_lesson_progress`,
  `exercise_submissions`
- `units` columns: `cefr_level`, `order_index`, `title`, `description`
- `lessons` columns: `unit_id`, `order_index`, `title`, `theory_content_json`,
  `xp_reward`
- `exercises` columns: `lesson_id`, `order_index`, `type`, `prompt`,
  `payload_json`, `explanation`, `points`
- `student_lesson_progress` columns: `user_id`, `lesson_id`, `status`,
  `score`, `xp_earned`, `completed_at` (the request pins these six for the
  progress/submission pair; `student_lesson_progress` owns them)
- `exercise_submissions` rows: keyed by `user_id`, `lesson_id`, plus the
  exercise reference, the submitted payload, correctness, points earned, and
  timestamp (append-only; exact field names settled in the data model)
- Endpoints: `GET /api/learning/units?level=A1`,
  `GET /api/learning/lessons/{lessonId}`,
  `POST /api/learning/exercises/{exerciseId}/submit`,
  `POST /api/learning/lessons/{lessonId}/complete`
- Submit response fields: `correct`, `explanation`, `correctAnswer`,
  `pointsEarned`
- Exercise types: `drag_drop_sentence`, `matching_puzzle`, `guess_the_word`,
  `multiple_choice`
- Lesson steps: `theory | practice | summary`
- Components/services: `LessonPlayerStore`, `SpeechService`,
  `DragDropSentenceComponent`, `MatchingPuzzleComponent`,
  `GuessTheWordComponent`
- Speech: `speechSynthesis`, `en-US`, slower rate `0.8`
- Celebration: `canvas-confetti`
- Pronouns: `I, You, He, She, It, We, They`
- Unit title: `Subject Pronouns`
- Lesson titles: `Singular Pronouns (I, You, He, She, It)`,
  `Plural Pronouns & Review (We, You, They)`
- Clue examples: `Maria`, `The dog`, `Carlos and I` → `She`, `It`, `We`;
  `___ is my brother (Carlos)`