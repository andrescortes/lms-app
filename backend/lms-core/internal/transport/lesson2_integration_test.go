package transport

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lms-app/backend/lms-core/internal/model"
)

// TestIntegration_Lesson2Flow proves Lesson 2 is served content-driven: the
// same engine, handlers, and graders that serve Lesson 1 serve the plural
// pronouns lesson with its own seeded theory and mixed exercises, with no UI
// or handler changes (FR-003, FR-010). It reuses the real-router harness from
// integration_test.go over a fresh temp SQLite DB with the full seed applied.
func TestIntegration_Lesson2Flow(t *testing.T) {
	router := newLearningIntegrationRouter(t)

	// 1. Lesson content: We/You (plural)/They theory cards and six mixed
	//    exercises in seeded order, answer keys stripped (FR-005).
	var detail model.LessonDetail
	t.Run("GetLesson", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodGet, "/api/learning/lessons/a1-u1-l2", ""))

		AssertStatus(t, rr, http.StatusOK)
		if err := DecodeJSON(rr, &detail); err != nil {
			t.Fatalf("get lesson 2: failed to decode response: %v", err)
		}
		if detail.ID != "a1-u1-l2" || detail.XPReward != 75 {
			t.Errorf("get lesson 2: unexpected lesson: %+v", detail)
		}
		if len(detail.TheoryCards) != 3 {
			t.Fatalf("get lesson 2: expected 3 theory cards, got %d", len(detail.TheoryCards))
		}
		expectedPronouns := []string{"We", "You", "They"}
		for i, card := range detail.TheoryCards {
			if card.Pronoun != expectedPronouns[i] {
				t.Errorf("get lesson 2: theory card %d: expected %q, got %q", i, expectedPronouns[i], card.Pronoun)
			}
			if card.Spanish == "" || card.Rule == "" || card.Example == "" {
				t.Errorf("get lesson 2: theory card %s missing fields: %+v", card.Pronoun, card)
			}
		}
		if len(detail.Exercises) != 6 {
			t.Fatalf("get lesson 2: expected 6 exercises, got %d", len(detail.Exercises))
		}
		expectedTypes := []string{
			model.ExerciseTypeDragDropSentence,
			model.ExerciseTypeMatchingPuzzle,
			model.ExerciseTypeGuessTheWord,
			model.ExerciseTypeDragDropSentence,
			model.ExerciseTypeMatchingPuzzle,
			model.ExerciseTypeGuessTheWord,
		}
		for i, ex := range detail.Exercises {
			if ex.Type != expectedTypes[i] {
				t.Errorf("get lesson 2: exercise %d: expected type %s, got %s", i, expectedTypes[i], ex.Type)
			}
			if ex.OrderIndex != i+1 {
				t.Errorf("get lesson 2: exercise %s has order_index %d, expected seeded order", ex.ID, ex.OrderIndex)
			}
		}
		body := rr.Body.String()
		for _, forbidden := range []string{"correctOrder", "targetWord", "correctIndex"} {
			if strings.Contains(body, forbidden) {
				t.Errorf("get lesson 2: response leaks answer key %q", forbidden)
			}
		}
		for _, ex := range detail.Exercises {
			if ex.Type == model.ExerciseTypeMatchingPuzzle && strings.Contains(string(ex.Payload), "pronoun") {
				t.Errorf("get lesson 2: matching payload leaks pronoun answers: %s", ex.Payload)
			}
		}
	})

	// 2. Grading behaves exactly as in Lesson 1, per exercise type: correct
	//    answers earn 10 points each; incorrect ones earn 0 with an
	//    explanation. Three review exercises are answered wrong on purpose to
	//    exercise the incorrect path on drag-drop and matching too.
	submissions := []struct {
		name        string
		exerciseID  string
		body        string
		wantCorrect bool
	}{
		{"DragDropCorrect", "a1-u1-l2-e1",
			`{"answer":{"slots":["We","are","good","friends"]}}`, true},
		{"MatchingCorrect", "a1-u1-l2-e2",
			`{"answer":{"pairs":[{"clue":"Ana and Carlos","pronoun":"They"},{"clue":"You and Ana","pronoun":"You"},{"clue":"Maria and I","pronoun":"We"}]}}`, true},
		{"GuessCorrectCaseInsensitive", "a1-u1-l2-e3",
			`{"answer":"they"}`, true},
		{"DragDropReviewWrong", "a1-u1-l2-e4",
			`{"answer":{"slots":["He","am","tall"]}}`, false},
		{"MatchingReviewWrong", "a1-u1-l2-e5",
			`{"answer":{"pairs":[{"clue":"Maria","pronoun":"He"},{"clue":"Carlos","pronoun":"She"},{"clue":"The cat","pronoun":"It"}]}}`, false},
		{"GuessReviewCorrect", "a1-u1-l2-e6",
			`{"answer":"it"}`, true},
	}

	for _, sub := range submissions {
		t.Run(sub.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, learningStudentRequest(http.MethodPost,
				"/api/learning/exercises/"+sub.exerciseID+"/submit", sub.body))

			AssertStatus(t, rr, http.StatusOK)
			var result model.SubmitResult
			if err := DecodeJSON(rr, &result); err != nil {
				t.Fatalf("%s: failed to decode response: %v", sub.name, err)
			}
			if result.Correct != sub.wantCorrect {
				t.Errorf("%s: expected correct=%v, got %v", sub.name, sub.wantCorrect, result.Correct)
			}
			wantPoints := 0
			if sub.wantCorrect {
				wantPoints = 10
			}
			if result.PointsEarned != wantPoints {
				t.Errorf("%s: expected %d points, got %d", sub.name, wantPoints, result.PointsEarned)
			}
			if result.Explanation == "" {
				t.Errorf("%s: expected an explanation on every submission", sub.name)
			}
		})
	}

	// 3. The duplicate guard is per (student, exercise), exactly as Lesson 1.
	t.Run("SubmitDuplicate", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodPost,
			"/api/learning/exercises/a1-u1-l2-e3/submit", `{"answer":"they"}`))
		AssertStatus(t, rr, http.StatusConflict)
	})

	// 4. Malformed payloads are rejected before grading, nothing persisted.
	t.Run("SubmitMalformed", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodPost,
			"/api/learning/exercises/a1-u1-l2-e1/submit", `{"answer":{"nope":1}}`))
		AssertStatus(t, rr, http.StatusBadRequest)
	})

	// 5. Completion awards the 75 XP reward exactly once on top of the earned
	//    score (4 correct submissions x 10 = 40, so 40 + 75 = 115), and is
	//    idempotent.
	var first, second model.ProgressSummary
	t.Run("CompleteLesson", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodPost, "/api/learning/lessons/a1-u1-l2/complete", ""))

		AssertStatus(t, rr, http.StatusOK)
		if err := DecodeJSON(rr, &first); err != nil {
			t.Fatalf("complete lesson 2: failed to decode response: %v", err)
		}
		if first.Status != model.ProgressStatusCompleted {
			t.Errorf("complete lesson 2: expected COMPLETED, got %s", first.Status)
		}
		if first.Score != 40 {
			t.Errorf("complete lesson 2: expected score 40, got %d", first.Score)
		}
		if first.XPEarned != 115 {
			t.Errorf("complete lesson 2: expected xp 115 (40 + 75 reward), got %d", first.XPEarned)
		}
		if first.CompletedAt == nil {
			t.Error("complete lesson 2: expected completed_at to be stamped")
		}
	})
	t.Run("CompleteLesson_Idempotent", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodPost, "/api/learning/lessons/a1-u1-l2/complete", ""))

		AssertStatus(t, rr, http.StatusOK)
		if err := DecodeJSON(rr, &second); err != nil {
			t.Fatalf("complete lesson 2 again: failed to decode response: %v", err)
		}
		if second.XPEarned != first.XPEarned {
			t.Errorf("complete lesson 2 again: XP must not be re-awarded (%d vs %d)", second.XPEarned, first.XPEarned)
		}
		if second.CompletedAt == nil || *second.CompletedAt != *first.CompletedAt {
			t.Error("complete lesson 2 again: completed_at must stay unchanged")
		}
	})

	// 6. The catalog reflects Lesson 2 completion and score for this student.
	t.Run("ProgressVisibleInCatalog", func(t *testing.T) {
		var units []model.Unit
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodGet, "/api/learning/units?level=A1", ""))

		AssertStatus(t, rr, http.StatusOK)
		if err := DecodeJSON(rr, &units); err != nil {
			t.Fatalf("catalog: failed to decode response: %v", err)
		}
		if len(units) != 1 || len(units[0].Lessons) != 2 {
			t.Fatalf("catalog: unexpected shape: %+v", units)
		}
		l2 := units[0].Lessons[1]
		if l2.ID != "a1-u1-l2" {
			t.Fatalf("catalog: expected lesson 2 second, got %s", l2.ID)
		}
		if !l2.Completed {
			t.Error("catalog: lesson 2 should be completed")
		}
		if l2.Score == nil || *l2.Score != 40 {
			t.Errorf("catalog: expected lesson 2 score 40, got %v", l2.Score)
		}
		// Lesson 1 was never touched by this student.
		if units[0].Lessons[0].Completed {
			t.Error("catalog: lesson 1 must stay incomplete for a student who never played it")
		}
	})
}
