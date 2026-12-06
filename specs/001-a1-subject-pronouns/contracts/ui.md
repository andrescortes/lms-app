# UI Contract — CEFR A1 Learning Module (Unit 1 Subject Pronouns)

Contract for the Angular frontend: routes, lesson player state, component and
service identifiers that consumers and tests code against. All identifiers
marked **[pinned]** are copied verbatim from the spec's Verbatim Constraints.

## Routes **[pinned: lazy-loaded, sign-in-protected]**

Two flat lazy sibling routes, inserted before the terminal `**` redirect in
`app.routes.ts`, both `canActivate: [authGuard]`:

| Path | Screen | Component |
|---|---|---|
| `learning` | A1 learning catalog (Unit 1 with lessons, completion status + score) | `LearningCatalogComponent` |
| `learning/:lessonId` | Lesson player (theory → practice → summary) | `LessonPlayerComponent` |

The catalog lists Unit 1 "Subject Pronouns" with its lessons in order and the
student's persisted completion status per lesson; "Start lesson" navigates to
the lazy player route.

## Lesson player state

- Lesson steps **[pinned]**: `theory | practice | summary` — the current step
  tracked by the store; only one stage renders at a time; practice is locked
  until theory is started; feedback shows after each submission; summary fires
  on lesson completion.
- Progress status per lesson (persisted): none → in progress (first
  submission) → completed (XP awarded once; re-completing is a no-op).

## Store **[pinned]**

`LessonPlayerStore` (built on `@ngrx/signals`) tracks:

- current step (`theory | practice | summary`)
- current exercise index
- streak counter (consecutive correct answers; best streak shown in summary)
- hints used
- XP earned
- computed progress percentage

## Components & services **[pinned]**

- `LessonPlayerStore` — lesson player state store.
- `SpeechService` — uses `window.speechSynthesis` with an `en-US` voice, a
  slower 0.8x rate option, and graceful degradation (hidden/disabled speaker
  controls) when the API is unavailable.
- `DragDropSentenceComponent` — word-bank chips into drop slots (CDK
  drag-drop) plus tap-to-place for touch/keyboard.
- `MatchingPuzzleComponent` — subject clues paired with pronoun tiles; snap/lock
  feedback for correct pairs, reset for incorrect ones.
- `GuessTheWordComponent` — letter-slot puzzle with contextual clue,
  on-screen letter tiles/keyboard, progressive Hint control (first letter,
  then grammar tip; never beyond the seeded hint levels), audio cue.

Supporting (non-pinned) pieces: `LearningApiService`, `LucideIconComponent`,
`SpeakButtonComponent`, `TheoryCardsComponent`, `FeedbackBannerComponent`,
`LessonSummaryComponent`.

## Speech & celebration **[pinned]**

- Speech: `speechSynthesis`, `en-US`, slower rate `0.8`. Every pronoun, example
  sentence, and feedback text is speakable; unsupported browsers degrade to
  hidden/disabled controls.
- Celebration: `canvas-confetti` fires once on summary entry (skipped under
  `prefers-reduced-motion: reduce`).

## Seeded content identifiers **[pinned]**

- Pronouns: `I, You, He, She, It, We, They`
- Unit title: `Subject Pronouns` (level A1)
- Lesson titles: `Singular Pronouns (I, You, He, She, It)`,
  `Plural Pronouns & Review (We, You, They)`
- Clue examples: `Maria`, `The dog`, `Carlos and I` → `She`, `It`, `We`;
  `___ is my brother (Carlos)`
- Lesson 1 exercises: 2 `drag_drop_sentence`, 2 `matching_puzzle`, 2
  `guess_the_word`; Lesson 2: six mixed exercises. 10 points per exercise;
  XP rewards 50 (Lesson 1) and 75 (Lesson 2).

## Accessibility contract

All games fully operable by keyboard and touch; predictable focus movement;
feedback announced through an ARIA live region with focus moved to the
Continue control; animations respect `prefers-reduced-motion`.
