// Package service holds the pure domain logic of the lms-core learning
// module. Grading is server-side (FR-006, FR-007): every submitted answer is
// validated against the exercise's answer key, which never leaves the server
// before grading (FR-005). The graders are pure functions: no store, no
// network, no clock — directly unit-testable.
package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"lms-app/backend/lms-core/internal/model"
)

// ErrMalformedAnswer marks a submitted answer that does not match the
// exercise type's expected shape (missing key, wrong JSON type, unknown
// field, or JSON null). The handler maps it to 400 and never persists the
// submission as graded. Any other error returned by Grade indicates an
// exercise content problem (invalid payload, unknown type) — not the
// student's fault — and is surfaced as-is.
var ErrMalformedAnswer = errors.New("malformed answer")

// Payload shapes (data-model.md). payload_json carries the answer key and is
// never sent to the browser.
type dragDropPayload struct {
	Words        []string `json:"words"`
	Slots        int      `json:"slots"`
	CorrectOrder []string `json:"correctOrder"`
}

type matchingPair struct {
	Clue    string `json:"clue"`
	Pronoun string `json:"pronoun"`
}

type matchingPayload struct {
	Pairs []matchingPair `json:"pairs"`
}

type guessPayload struct {
	TargetWord string `json:"targetWord"`
	Clue       string `json:"clue"`
	HintFirst  string `json:"hintFirst"`
	HintTip    string `json:"hintTip"`
}

type choicePayload struct {
	Options      []string `json:"options"`
	CorrectIndex int      `json:"correctIndex"`
}

// Grade validates one submitted answer against the exercise's answer key and
// returns the pinned submit result (FR-006): correct, explanation (always the
// exercise's grammar explanation, right or wrong), correctAnswer (revealed
// after grading, derived from the answer key), and pointsEarned (the
// exercise's points when correct, 0 otherwise).
//
// The answer argument is the per-type payload from the submit envelope
// ({"answer": <payload>}); its shape is validated strictly here — a mismatch
// returns an error wrapping ErrMalformedAnswer (handler: 400, not persisted).
func Grade(exercise model.ExerciseRow, answer json.RawMessage) (model.SubmitResult, error) {
	switch exercise.Type {
	case model.ExerciseTypeDragDropSentence:
		return gradeDragDropSentence(exercise, answer)
	case model.ExerciseTypeMatchingPuzzle:
		return gradeMatchingPuzzle(exercise, answer)
	case model.ExerciseTypeGuessTheWord:
		return gradeGuessTheWord(exercise, answer)
	case model.ExerciseTypeMultipleChoice:
		return gradeMultipleChoice(exercise, answer)
	default:
		return model.SubmitResult{}, fmt.Errorf("grading exercise %q: unknown exercise type %q", exercise.ID, exercise.Type)
	}
}

// gradeDragDropSentence grades slot ordering (FR-007): the submitted ordered
// word array must match the exercise's correctOrder exactly.
// Answer shape: { "slots": ["She", "is", "my", "sister"] }.
func gradeDragDropSentence(exercise model.ExerciseRow, answer json.RawMessage) (model.SubmitResult, error) {
	var payload dragDropPayload
	if err := json.Unmarshal([]byte(exercise.PayloadJSON), &payload); err != nil {
		return model.SubmitResult{}, fmt.Errorf("grading exercise %q: decoding payload: %w", exercise.ID, err)
	}
	if len(payload.CorrectOrder) == 0 {
		return model.SubmitResult{}, fmt.Errorf("grading exercise %q: payload has an empty correctOrder", exercise.ID)
	}

	var submitted struct {
		Slots *[]string `json:"slots"`
	}
	if err := decodeAnswerObject(answer, &submitted); err != nil {
		return model.SubmitResult{}, err
	}
	if submitted.Slots == nil {
		return model.SubmitResult{}, fmt.Errorf("%w: drag_drop_sentence answer requires a \"slots\" array", ErrMalformedAnswer)
	}
	slots := *submitted.Slots

	correct := len(slots) == len(payload.CorrectOrder)
	if correct {
		for i := range payload.CorrectOrder {
			if slots[i] != payload.CorrectOrder[i] {
				correct = false
				break
			}
		}
	}
	return buildResult(exercise, correct, payload.CorrectOrder)
}

// gradeMatchingPuzzle grades full pair correctness (FR-007): every seeded
// clue must appear exactly once, paired with its pronoun. The submitted pair
// order does not matter; extra, missing, or duplicated pairs are incorrect.
// Clue and pronoun matching is exact — tiles are selections, not fill-in text.
// Answer shape: { "pairs": [ { "clue": "Maria", "pronoun": "She" }, ... ] }.
func gradeMatchingPuzzle(exercise model.ExerciseRow, answer json.RawMessage) (model.SubmitResult, error) {
	var payload matchingPayload
	if err := json.Unmarshal([]byte(exercise.PayloadJSON), &payload); err != nil {
		return model.SubmitResult{}, fmt.Errorf("grading exercise %q: decoding payload: %w", exercise.ID, err)
	}
	if len(payload.Pairs) == 0 {
		return model.SubmitResult{}, fmt.Errorf("grading exercise %q: payload has no pairs", exercise.ID)
	}
	byClue := make(map[string]string, len(payload.Pairs))
	for _, p := range payload.Pairs {
		if p.Clue == "" || p.Pronoun == "" {
			return model.SubmitResult{}, fmt.Errorf("grading exercise %q: payload has an incomplete pair", exercise.ID)
		}
		if _, dup := byClue[p.Clue]; dup {
			return model.SubmitResult{}, fmt.Errorf("grading exercise %q: payload has duplicate clue %q", exercise.ID, p.Clue)
		}
		byClue[p.Clue] = p.Pronoun
	}

	var submitted struct {
		Pairs *[]matchingPair `json:"pairs"`
	}
	if err := decodeAnswerObject(answer, &submitted); err != nil {
		return model.SubmitResult{}, err
	}
	if submitted.Pairs == nil {
		return model.SubmitResult{}, fmt.Errorf("%w: matching_puzzle answer requires a \"pairs\" array", ErrMalformedAnswer)
	}
	pairs := *submitted.Pairs

	correct := len(pairs) == len(payload.Pairs)
	if correct {
		seen := make(map[string]bool, len(pairs))
		for _, p := range pairs {
			want, ok := byClue[p.Clue]
			if !ok || seen[p.Clue] || want != p.Pronoun {
				correct = false
				break
			}
			seen[p.Clue] = true
		}
	}
	return buildResult(exercise, correct, payload.Pairs)
}

// gradeGuessTheWord grades a case-insensitive word match (FR-007). The answer
// is the guessed word as a bare JSON string: "he", "HE", and " He " are all
// correct for target word HE. Nothing beyond the seeded hint levels is
// revealed here; the full target word is only in correctAnswer, after grading.
func gradeGuessTheWord(exercise model.ExerciseRow, answer json.RawMessage) (model.SubmitResult, error) {
	var payload guessPayload
	if err := json.Unmarshal([]byte(exercise.PayloadJSON), &payload); err != nil {
		return model.SubmitResult{}, fmt.Errorf("grading exercise %q: decoding payload: %w", exercise.ID, err)
	}
	if payload.TargetWord == "" {
		return model.SubmitResult{}, fmt.Errorf("grading exercise %q: payload has an empty targetWord", exercise.ID)
	}

	word, err := decodeAnswerString(answer)
	if err != nil {
		return model.SubmitResult{}, err
	}

	correct := strings.EqualFold(strings.TrimSpace(word), strings.TrimSpace(payload.TargetWord))
	return buildResult(exercise, correct, payload.TargetWord)
}

// gradeMultipleChoice grades option selection (FR-007): the answer's selected
// option index must equal the payload's correctIndex.
// Answer shape: { "index": 0 }.
func gradeMultipleChoice(exercise model.ExerciseRow, answer json.RawMessage) (model.SubmitResult, error) {
	var payload choicePayload
	if err := json.Unmarshal([]byte(exercise.PayloadJSON), &payload); err != nil {
		return model.SubmitResult{}, fmt.Errorf("grading exercise %q: decoding payload: %w", exercise.ID, err)
	}
	if len(payload.Options) == 0 || payload.CorrectIndex < 0 || payload.CorrectIndex >= len(payload.Options) {
		return model.SubmitResult{}, fmt.Errorf("grading exercise %q: payload has invalid options/correctIndex", exercise.ID)
	}

	var submitted struct {
		Index *int `json:"index"`
	}
	if err := decodeAnswerObject(answer, &submitted); err != nil {
		return model.SubmitResult{}, err
	}
	if submitted.Index == nil {
		return model.SubmitResult{}, fmt.Errorf("%w: multiple_choice answer requires an \"index\" integer", ErrMalformedAnswer)
	}

	correct := *submitted.Index == payload.CorrectIndex
	return buildResult(exercise, correct, payload.Options[payload.CorrectIndex])
}

// buildResult assembles the pinned submit response: explanation always comes
// from the exercise row (SC-002), points only when correct, and the correct
// answer is derived from the answer key — revealed to the student only here,
// after grading (FR-005, FR-006).
func buildResult(exercise model.ExerciseRow, correct bool, correctAnswer any) (model.SubmitResult, error) {
	encoded, err := json.Marshal(correctAnswer)
	if err != nil {
		return model.SubmitResult{}, fmt.Errorf("grading exercise %q: encoding correct answer: %w", exercise.ID, err)
	}
	points := 0
	if correct {
		points = exercise.Points
	}
	return model.SubmitResult{
		Correct:       correct,
		Explanation:   exercise.Explanation,
		CorrectAnswer: encoded,
		PointsEarned:  points,
	}, nil
}

// decodeAnswerObject decodes one JSON answer object, rejecting JSON null and
// unknown fields: the per-type answer shape is validated strictly, so a
// mismatch is a malformed answer (400), not a silent zero.
func decodeAnswerObject(answer json.RawMessage, target any) error {
	trimmed := bytes.TrimSpace(answer)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return fmt.Errorf("%w: answer must be a JSON object", ErrMalformedAnswer)
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("%w: answer does not match the exercise type's answer shape: %v", ErrMalformedAnswer, err)
	}
	return nil
}

// decodeAnswerString decodes the bare JSON string answer of guess_the_word.
// Numbers, objects, arrays, and null are malformed; an empty string is a
// (wrong) submission, not a malformed one.
func decodeAnswerString(answer json.RawMessage) (string, error) {
	trimmed := bytes.TrimSpace(answer)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return "", fmt.Errorf("%w: answer must be the guessed word as a JSON string", ErrMalformedAnswer)
	}
	var word *string
	if err := json.Unmarshal(trimmed, &word); err != nil {
		return "", fmt.Errorf("%w: answer must be the guessed word as a JSON string: %v", ErrMalformedAnswer, err)
	}
	if word == nil {
		return "", fmt.Errorf("%w: answer must be the guessed word as a JSON string", ErrMalformedAnswer)
	}
	return *word, nil
}
