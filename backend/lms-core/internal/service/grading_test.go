package service

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"lms-app/backend/lms-core/internal/model"
)

// Seeded payloads copied verbatim from 003_seed_a1_unit1.sql: the graders
// must accept exactly the answer shapes the seed content implies.
const (
	seedDragPayload   = `{"words":["She","is","my","sister"],"slots":4,"correctOrder":["She","is","my","sister"]}`
	seedMatchPayload  = `{"pairs":[{"clue":"Maria","pronoun":"She"},{"clue":"The dog","pronoun":"It"},{"clue":"Carlos and I","pronoun":"We"}]}`
	seedMatchAnswer   = `[{"clue":"Maria","pronoun":"She"},{"clue":"The dog","pronoun":"It"},{"clue":"Carlos and I","pronoun":"We"}]`
	seedGuessPayload  = `{"targetWord":"HE","clue":"___ is my brother (Carlos)","hintFirst":"H","hintTip":"Used for a male."}`
	seedChoicePayload = `{"options":["He","She","It","We"],"correctIndex":0}`
	seedExplanation   = "Grammar explanation under test."
)

func testExercise(typ, payload string) model.ExerciseRow {
	return model.ExerciseRow{
		ID:          "a1-u1-l1-e1",
		LessonID:    "a1-u1-l1",
		OrderIndex:  1,
		Type:        typ,
		Prompt:      "test prompt",
		PayloadJSON: payload,
		Explanation: seedExplanation,
		Points:      10,
	}
}

func rawAnswer(s string) json.RawMessage {
	if s == "" {
		return nil
	}
	return json.RawMessage(s)
}

func TestGrade(t *testing.T) {
	tests := []struct {
		name        string
		exercise    model.ExerciseRow
		answer      string // raw JSON answer; "" means no answer at all
		wantErr     bool   // expect an error
		wantContent bool   // for errors: expect ErrMalformedAnswer vs content error
		wantCorrect bool
		wantPoints  int
		wantAnswer  string // expected correctAnswer as JSON (normalized)
	}{
		// drag_drop_sentence — slot ordering (FR-007).
		{
			name:        "drag_drop: exact order is correct",
			exercise:    testExercise(model.ExerciseTypeDragDropSentence, seedDragPayload),
			answer:      `{"slots":["She","is","my","sister"]}`,
			wantCorrect: true,
			wantPoints:  10,
			wantAnswer:  `["She","is","my","sister"]`,
		},
		{
			name:        "drag_drop: swapped slots are incorrect",
			exercise:    testExercise(model.ExerciseTypeDragDropSentence, seedDragPayload),
			answer:      `{"slots":["is","She","my","sister"]}`,
			wantCorrect: false,
			wantPoints:  0,
			wantAnswer:  `["She","is","my","sister"]`,
		},
		{
			name:        "drag_drop: wrong word in a slot is incorrect",
			exercise:    testExercise(model.ExerciseTypeDragDropSentence, seedDragPayload),
			answer:      `{"slots":["She","is","my","brother"]}`,
			wantCorrect: false,
			wantPoints:  0,
			wantAnswer:  `["She","is","my","sister"]`,
		},
		{
			name:        "drag_drop: wrong slot count is incorrect",
			exercise:    testExercise(model.ExerciseTypeDragDropSentence, seedDragPayload),
			answer:      `{"slots":["She","is","my"]}`,
			wantCorrect: false,
			wantPoints:  0,
			wantAnswer:  `["She","is","my","sister"]`,
		},
		{
			name:        "drag_drop: empty slots array is incorrect",
			exercise:    testExercise(model.ExerciseTypeDragDropSentence, seedDragPayload),
			answer:      `{"slots":[]}`,
			wantCorrect: false,
			wantPoints:  0,
			wantAnswer:  `["She","is","my","sister"]`,
		},
		{
			name:        "drag_drop: missing slots key is malformed",
			exercise:    testExercise(model.ExerciseTypeDragDropSentence, seedDragPayload),
			answer:      `{}`,
			wantErr:     true,
			wantContent: true,
		},
		{
			name:        "drag_drop: non-string slot is malformed",
			exercise:    testExercise(model.ExerciseTypeDragDropSentence, seedDragPayload),
			answer:      `{"slots":["She",1,"my","sister"]}`,
			wantErr:     true,
			wantContent: true,
		},
		{
			name:        "drag_drop: null slots is malformed",
			exercise:    testExercise(model.ExerciseTypeDragDropSentence, seedDragPayload),
			answer:      `{"slots":null}`,
			wantErr:     true,
			wantContent: true,
		},
		{
			name:        "drag_drop: unknown answer field is malformed",
			exercise:    testExercise(model.ExerciseTypeDragDropSentence, seedDragPayload),
			answer:      `{"slots":["She","is","my","sister"],"extra":true}`,
			wantErr:     true,
			wantContent: true,
		},

		// matching_puzzle — full pair correctness (FR-007).
		{
			name:        "matching: all pairs correct",
			exercise:    testExercise(model.ExerciseTypeMatchingPuzzle, seedMatchPayload),
			answer:      `{"pairs":[{"clue":"Maria","pronoun":"She"},{"clue":"The dog","pronoun":"It"},{"clue":"Carlos and I","pronoun":"We"}]}`,
			wantCorrect: true,
			wantPoints:  10,
			wantAnswer:  seedMatchAnswer,
		},
		{
			name:        "matching: pair order does not matter",
			exercise:    testExercise(model.ExerciseTypeMatchingPuzzle, seedMatchPayload),
			answer:      `{"pairs":[{"clue":"Carlos and I","pronoun":"We"},{"clue":"The dog","pronoun":"It"},{"clue":"Maria","pronoun":"She"}]}`,
			wantCorrect: true,
			wantPoints:  10,
			wantAnswer:  seedMatchAnswer,
		},
		{
			name:        "matching: one wrong pronoun is incorrect",
			exercise:    testExercise(model.ExerciseTypeMatchingPuzzle, seedMatchPayload),
			answer:      `{"pairs":[{"clue":"Maria","pronoun":"He"},{"clue":"The dog","pronoun":"It"},{"clue":"Carlos and I","pronoun":"We"}]}`,
			wantCorrect: false,
			wantPoints:  0,
			wantAnswer:  seedMatchAnswer,
		},
		{
			name:        "matching: partial pairs are incorrect",
			exercise:    testExercise(model.ExerciseTypeMatchingPuzzle, seedMatchPayload),
			answer:      `{"pairs":[{"clue":"Maria","pronoun":"She"},{"clue":"The dog","pronoun":"It"}]}`,
			wantCorrect: false,
			wantPoints:  0,
			wantAnswer:  seedMatchAnswer,
		},
		{
			name:        "matching: duplicated clue is incorrect even with full count",
			exercise:    testExercise(model.ExerciseTypeMatchingPuzzle, seedMatchPayload),
			answer:      `{"pairs":[{"clue":"Maria","pronoun":"She"},{"clue":"The dog","pronoun":"It"},{"clue":"The dog","pronoun":"It"}]}`,
			wantCorrect: false,
			wantPoints:  0,
			wantAnswer:  seedMatchAnswer,
		},
		{
			name:        "matching: unknown clue is incorrect",
			exercise:    testExercise(model.ExerciseTypeMatchingPuzzle, seedMatchPayload),
			answer:      `{"pairs":[{"clue":"Maria","pronoun":"She"},{"clue":"The dog","pronoun":"It"},{"clue":"Nobody","pronoun":"It"}]}`,
			wantCorrect: false,
			wantPoints:  0,
			wantAnswer:  seedMatchAnswer,
		},
		{
			name:        "matching: missing pairs key is malformed",
			exercise:    testExercise(model.ExerciseTypeMatchingPuzzle, seedMatchPayload),
			answer:      `{}`,
			wantErr:     true,
			wantContent: true,
		},
		{
			name:        "matching: non-array pairs is malformed",
			exercise:    testExercise(model.ExerciseTypeMatchingPuzzle, seedMatchPayload),
			answer:      `{"pairs":{"clue":"Maria","pronoun":"She"}}`,
			wantErr:     true,
			wantContent: true,
		},
		{
			name:        "matching: pair missing pronoun field grades incorrect",
			exercise:    testExercise(model.ExerciseTypeMatchingPuzzle, seedMatchPayload),
			answer:      `{"pairs":[{"clue":"Maria"}]}`,
			wantCorrect: false, // shape-valid strings; missing pronoun grades incorrect, not 400
			wantPoints:  0,
			wantAnswer:  seedMatchAnswer,
		},

		// guess_the_word — case-insensitive word match (FR-007).
		{
			name:        "guess: exact word is correct",
			exercise:    testExercise(model.ExerciseTypeGuessTheWord, seedGuessPayload),
			answer:      `"HE"`,
			wantCorrect: true,
			wantPoints:  10,
			wantAnswer:  `"HE"`,
		},
		{
			name:        "guess: lowercase is correct",
			exercise:    testExercise(model.ExerciseTypeGuessTheWord, seedGuessPayload),
			answer:      `"he"`,
			wantCorrect: true,
			wantPoints:  10,
			wantAnswer:  `"HE"`,
		},
		{
			name:        "guess: mixed case with padding is correct",
			exercise:    testExercise(model.ExerciseTypeGuessTheWord, seedGuessPayload),
			answer:      `" He "`,
			wantCorrect: true,
			wantPoints:  10,
			wantAnswer:  `"HE"`,
		},
		{
			name:        "guess: wrong word is incorrect",
			exercise:    testExercise(model.ExerciseTypeGuessTheWord, seedGuessPayload),
			answer:      `"SHE"`,
			wantCorrect: false,
			wantPoints:  0,
			wantAnswer:  `"HE"`,
		},
		{
			name:        "guess: empty string is incorrect, not malformed",
			exercise:    testExercise(model.ExerciseTypeGuessTheWord, seedGuessPayload),
			answer:      `""`,
			wantCorrect: false,
			wantPoints:  0,
			wantAnswer:  `"HE"`,
		},
		{
			name:        "guess: number answer is malformed",
			exercise:    testExercise(model.ExerciseTypeGuessTheWord, seedGuessPayload),
			answer:      `42`,
			wantErr:     true,
			wantContent: true,
		},
		{
			name:        "guess: object answer is malformed",
			exercise:    testExercise(model.ExerciseTypeGuessTheWord, seedGuessPayload),
			answer:      `{"word":"he"}`,
			wantErr:     true,
			wantContent: true,
		},
		{
			name:        "guess: null answer is malformed",
			exercise:    testExercise(model.ExerciseTypeGuessTheWord, seedGuessPayload),
			answer:      `null`,
			wantErr:     true,
			wantContent: true,
		},

		// multiple_choice — option selection (FR-007).
		{
			name:        "choice: correct index is correct",
			exercise:    testExercise(model.ExerciseTypeMultipleChoice, seedChoicePayload),
			answer:      `{"index":0}`,
			wantCorrect: true,
			wantPoints:  10,
			wantAnswer:  `"He"`,
		},
		{
			name:        "choice: wrong index is incorrect",
			exercise:    testExercise(model.ExerciseTypeMultipleChoice, seedChoicePayload),
			answer:      `{"index":2}`,
			wantCorrect: false,
			wantPoints:  0,
			wantAnswer:  `"He"`,
		},
		{
			name:        "choice: out-of-range index is incorrect",
			exercise:    testExercise(model.ExerciseTypeMultipleChoice, seedChoicePayload),
			answer:      `{"index":9}`,
			wantCorrect: false,
			wantPoints:  0,
			wantAnswer:  `"He"`,
		},
		{
			name:        "choice: missing index key is malformed",
			exercise:    testExercise(model.ExerciseTypeMultipleChoice, seedChoicePayload),
			answer:      `{}`,
			wantErr:     true,
			wantContent: true,
		},
		{
			name:        "choice: non-integer index is malformed",
			exercise:    testExercise(model.ExerciseTypeMultipleChoice, seedChoicePayload),
			answer:      `{"index":"0"}`,
			wantErr:     true,
			wantContent: true,
		},
		{
			name:        "choice: fractional index is malformed",
			exercise:    testExercise(model.ExerciseTypeMultipleChoice, seedChoicePayload),
			answer:      `{"index":0.5}`,
			wantErr:     true,
			wantContent: true,
		},

		// Missing/empty answers and unknown types.
		{
			name:        "no answer at all is malformed",
			exercise:    testExercise(model.ExerciseTypeDragDropSentence, seedDragPayload),
			answer:      "",
			wantErr:     true,
			wantContent: true,
		},
		{
			name:        "answer that is a bare array is malformed",
			exercise:    testExercise(model.ExerciseTypeMatchingPuzzle, seedMatchPayload),
			answer:      `["She"]`,
			wantErr:     true,
			wantContent: true,
		},
		{
			name:        "unknown exercise type is a content error, not malformed",
			exercise:    testExercise("fill_in_blank", seedDragPayload),
			answer:      `{"slots":["She"]}`,
			wantErr:     true,
			wantContent: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Grade(tt.exercise, rawAnswer(tt.answer))

			if tt.wantErr {
				if err == nil {
					t.Fatalf("Grade() error = nil, want error")
				}
				if tt.wantContent {
					if !errors.Is(err, ErrMalformedAnswer) {
						t.Errorf("Grade() error = %v, want it to wrap ErrMalformedAnswer", err)
					}
				} else if errors.Is(err, ErrMalformedAnswer) {
					t.Errorf("Grade() error = %v, want a content error (not ErrMalformedAnswer)", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("Grade() unexpected error: %v", err)
			}
			if got.Correct != tt.wantCorrect {
				t.Errorf("Grade() correct = %v, want %v", got.Correct, tt.wantCorrect)
			}
			if got.PointsEarned != tt.wantPoints {
				t.Errorf("Grade() pointsEarned = %d, want %d", got.PointsEarned, tt.wantPoints)
			}
			if got.Explanation != seedExplanation {
				t.Errorf("Grade() explanation = %q, want the exercise explanation %q", got.Explanation, seedExplanation)
			}
			assertJSONEqual(t, "correctAnswer", string(got.CorrectAnswer), tt.wantAnswer)
		})
	}
}

func TestGrade_SeededContentAcceptsPinnedAnswers(t *testing.T) {
	// The pinned seed clues must grade exactly as the data model describes:
	// Maria->She, The dog->It, Carlos and I->We (matching), "___ is my
	// brother (Carlos)" -> HE (guess, case-insensitive), and the drag-drop
	// sentence orders.
	cases := []struct {
		name     string
		exercise model.ExerciseRow
		answer   string
	}{
		{
			name:     "seed a1-u1-l1-e3 matching",
			exercise: testExercise(model.ExerciseTypeMatchingPuzzle, seedMatchPayload),
			answer:   `{"pairs":[{"clue":"Maria","pronoun":"She"},{"clue":"The dog","pronoun":"It"},{"clue":"Carlos and I","pronoun":"We"}]}`,
		},
		{
			name:     "seed a1-u1-l1-e5 guess lowercase",
			exercise: testExercise(model.ExerciseTypeGuessTheWord, seedGuessPayload),
			answer:   `"he"`,
		},
		{
			name:     "seed a1-u1-l1-e1 drag_drop",
			exercise: testExercise(model.ExerciseTypeDragDropSentence, seedDragPayload),
			answer:   `{"slots":["She","is","my","sister"]}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Grade(tc.exercise, rawAnswer(tc.answer))
			if err != nil {
				t.Fatalf("Grade() unexpected error: %v", err)
			}
			if !got.Correct || got.PointsEarned != 10 {
				t.Errorf("seeded pinned answer did not grade correct: %+v", got)
			}
		})
	}
}

func TestGrade_ContentErrors(t *testing.T) {
	// Broken exercise payloads are content errors, never ErrMalformedAnswer:
	// they must not be blamed on the student's answer.
	cases := []struct {
		name     string
		exercise model.ExerciseRow
		answer   string
	}{
		{
			name:     "invalid payload JSON",
			exercise: testExercise(model.ExerciseTypeDragDropSentence, `not json`),
			answer:   `{"slots":["She"]}`,
		},
		{
			name:     "empty correctOrder",
			exercise: testExercise(model.ExerciseTypeDragDropSentence, `{"words":[],"slots":0,"correctOrder":[]}`),
			answer:   `{"slots":[]}`,
		},
		{
			name:     "matching payload without pairs",
			exercise: testExercise(model.ExerciseTypeMatchingPuzzle, `{"pairs":[]}`),
			answer:   `{"pairs":[]}`,
		},
		{
			name:     "matching payload with duplicate clue",
			exercise: testExercise(model.ExerciseTypeMatchingPuzzle, `{"pairs":[{"clue":"Maria","pronoun":"She"},{"clue":"Maria","pronoun":"He"}]}`),
			answer:   `{"pairs":[{"clue":"Maria","pronoun":"She"}]}`,
		},
		{
			name:     "guess payload without targetWord",
			exercise: testExercise(model.ExerciseTypeGuessTheWord, `{"clue":"___"}`),
			answer:   `"he"`,
		},
		{
			name:     "choice payload with out-of-range correctIndex",
			exercise: testExercise(model.ExerciseTypeMultipleChoice, `{"options":["He"],"correctIndex":3}`),
			answer:   `{"index":0}`,
		},
		{
			name:     "choice payload without options",
			exercise: testExercise(model.ExerciseTypeMultipleChoice, `{"options":[],"correctIndex":0}`),
			answer:   `{"index":0}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Grade(tc.exercise, rawAnswer(tc.answer))
			if err == nil {
				t.Fatalf("Grade() error = nil, want content error")
			}
			if errors.Is(err, ErrMalformedAnswer) {
				t.Errorf("Grade() error = %v, want a content error (not ErrMalformedAnswer)", err)
			}
		})
	}
}

func TestGrade_Purity(t *testing.T) {
	// Grading is deterministic and side-effect free: the same input grades
	// the same way twice, and the exercise row is not modified.
	exercise := testExercise(model.ExerciseTypeGuessTheWord, seedGuessPayload)
	original := exercise

	first, err := Grade(exercise, rawAnswer(`"he"`))
	if err != nil {
		t.Fatalf("first Grade() failed: %v", err)
	}
	second, err := Grade(exercise, rawAnswer(`"he"`))
	if err != nil {
		t.Fatalf("second Grade() failed: %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Errorf("Grade() is not deterministic: %+v vs %+v", first, second)
	}
	if exercise != original {
		t.Errorf("Grade() mutated the exercise row: %+v vs %+v", exercise, original)
	}
}

// assertJSONEqual compares two JSON documents structurally (key order and
// whitespace must not matter).
func assertJSONEqual(t *testing.T, label, gotJSON, wantJSON string) {
	t.Helper()
	var got, want any
	if err := json.Unmarshal([]byte(gotJSON), &got); err != nil {
		t.Fatalf("%s is not valid JSON (%q): %v", label, gotJSON, err)
	}
	if err := json.Unmarshal([]byte(wantJSON), &want); err != nil {
		t.Fatalf("expected %s %q is not valid JSON: %v", label, wantJSON, err)
	}
	gotNorm, _ := json.Marshal(got)
	wantNorm, _ := json.Marshal(want)
	if string(gotNorm) != string(wantNorm) {
		t.Errorf("%s = %s, want %s", label, gotNorm, wantNorm)
	}
}
