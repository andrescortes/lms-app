package transport

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lms-app/backend/lms-core/internal/model"
	"lms-app/backend/lms-core/internal/store"
)

func learningTestUser(role string) *TrustedUser {
	return &TrustedUser{
		ID:        "student-1",
		Role:      role,
		CEFRLevel: "A1",
		Email:     "student@example.com",
	}
}

func withTrustedUser(req *http.Request, user *TrustedUser) *http.Request {
	return req.WithContext(context.WithValue(req.Context(), trustedUserContextKey, user))
}

// seededGuessExercise is the verbatim graded exercise a1-u1-l1-e5 from the
// seed migration, used so handler tests grade against real content.
func seededGuessExercise() *model.ExerciseRow {
	return &model.ExerciseRow{
		ID:          "a1-u1-l1-e5",
		LessonID:    "a1-u1-l1",
		OrderIndex:  5,
		Type:        model.ExerciseTypeGuessTheWord,
		Prompt:      "Type the missing pronoun: ___ is my brother (Carlos).",
		PayloadJSON: `{"targetWord":"HE","clue":"___ is my brother (Carlos)","hintFirst":"H","hintTip":"Used for a male."}`,
		Explanation: "The missing pronoun is 'He', because Carlos is one male person.",
		Points:      10,
	}
}

func TestLearningHandler_ListUnits_Success(t *testing.T) {
	var gotUser, gotLevel string
	mockStore := &MockLearningStore{
		LoadUnitsWithProgressFunc: func(ctx context.Context, userID, level string) ([]model.Unit, error) {
			gotUser, gotLevel = userID, level
			return []model.Unit{{
				ID: "a1-u1", CefrLevel: "A1", OrderIndex: 1,
				Title: "Subject Pronouns", Description: "Learn subject pronouns.",
				Lessons: []model.UnitLesson{
					{ID: "a1-u1-l1", OrderIndex: 1, Title: "Singular Pronouns", XPReward: 50},
				},
			}}, nil
		},
	}

	handler := NewLearningHandler(mockStore)
	req := withTrustedUser(httptest.NewRequest(http.MethodGet, "/api/learning/units", nil), learningTestUser("student"))
	rr := httptest.NewRecorder()
	handler.ListUnits(rr, req)

	AssertStatus(t, rr, http.StatusOK)
	AssertContentType(t, rr, "application/json")

	if gotUser != "student-1" {
		t.Errorf("expected trusted user id 'student-1', got %q", gotUser)
	}
	// No ?level query: the store is asked for the trusted user's level.
	if gotLevel != "A1" {
		t.Errorf("expected default level 'A1' from trusted user, got %q", gotLevel)
	}

	var units []model.Unit
	if err := DecodeJSON(rr, &units); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(units) != 1 || units[0].ID != "a1-u1" {
		t.Errorf("unexpected units: %+v", units)
	}
}

func TestLearningHandler_ListUnits_ExplicitLevel(t *testing.T) {
	var gotLevel string
	mockStore := &MockLearningStore{
		LoadUnitsWithProgressFunc: func(ctx context.Context, userID, level string) ([]model.Unit, error) {
			gotLevel = level
			return []model.Unit{}, nil
		},
	}

	handler := NewLearningHandler(mockStore)
	req := withTrustedUser(httptest.NewRequest(http.MethodGet, "/api/learning/units?level=B2", nil), learningTestUser("student"))
	rr := httptest.NewRecorder()
	handler.ListUnits(rr, req)

	AssertStatus(t, rr, http.StatusOK)
	if gotLevel != "B2" {
		t.Errorf("expected level 'B2' from query, got %q", gotLevel)
	}
}

func TestLearningHandler_ListUnits_InvalidLevel(t *testing.T) {
	called := false
	mockStore := &MockLearningStore{
		LoadUnitsWithProgressFunc: func(ctx context.Context, userID, level string) ([]model.Unit, error) {
			called = true
			return nil, nil
		},
	}

	handler := NewLearningHandler(mockStore)
	req := withTrustedUser(httptest.NewRequest(http.MethodGet, "/api/learning/units?level=Z9", nil), learningTestUser("student"))
	rr := httptest.NewRecorder()
	handler.ListUnits(rr, req)

	AssertStatus(t, rr, http.StatusBadRequest)
	if called {
		t.Error("store must not be called for an invalid level")
	}
}

func TestLearningHandler_ListUnits_MissingTrustedUser(t *testing.T) {
	handler := NewLearningHandler(&MockLearningStore{})
	req := httptest.NewRequest(http.MethodGet, "/api/learning/units", nil)
	rr := httptest.NewRecorder()
	handler.ListUnits(rr, req)

	AssertStatus(t, rr, http.StatusUnauthorized)
}

func TestLearningHandler_NonStudentRole_Forbidden(t *testing.T) {
	handler := NewLearningHandler(&MockLearningStore{})
	calls := []struct {
		name string
		do   func() *httptest.ResponseRecorder
	}{
		{"units", func() *httptest.ResponseRecorder {
			rr := httptest.NewRecorder()
			handler.ListUnits(rr, withTrustedUser(httptest.NewRequest(http.MethodGet, "/api/learning/units", nil), learningTestUser("admin")))
			return rr
		}},
		{"lesson", func() *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodGet, "/api/learning/lessons/a1-u1-l1", nil)
			req.SetPathValue("lessonId", "a1-u1-l1")
			rr := httptest.NewRecorder()
			handler.GetLesson(rr, withTrustedUser(req, learningTestUser("teacher")))
			return rr
		}},
		{"submit", func() *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodPost, "/api/learning/exercises/a1-u1-l1-e5/submit", strings.NewReader(`{"answer":"he"}`))
			req.SetPathValue("exerciseId", "a1-u1-l1-e5")
			rr := httptest.NewRecorder()
			handler.SubmitAttempt(rr, withTrustedUser(req, learningTestUser("admin")))
			return rr
		}},
		{"complete", func() *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodPost, "/api/learning/lessons/a1-u1-l1/complete", nil)
			req.SetPathValue("lessonId", "a1-u1-l1")
			rr := httptest.NewRecorder()
			handler.CompleteLesson(rr, withTrustedUser(req, learningTestUser("teacher")))
			return rr
		}},
	}
	for _, c := range calls {
		t.Run(c.name, func(t *testing.T) {
			rr := c.do()
			AssertStatus(t, rr, http.StatusForbidden)
		})
	}
}

func TestLearningHandler_GetLesson_Success(t *testing.T) {
	lesson := &model.LessonRow{
		ID: "a1-u1-l1", UnitID: "a1-u1", OrderIndex: 1,
		Title:             "Singular Pronouns (I, You, He, She, It)",
		TheoryContentJSON: `[{"pronoun":"I","spanish":"yo","rule":"Used by the speaker.","example":"I am a student."}]`,
		XPReward:          50,
	}
	exercises := []model.ExerciseRow{
		{
			ID: "a1-u1-l1-e1", LessonID: "a1-u1-l1", OrderIndex: 1,
			Type:        model.ExerciseTypeDragDropSentence,
			Prompt:      "Build the sentence.",
			PayloadJSON: `{"words":["She","is","my","sister"],"slots":4,"correctOrder":["She","is","my","sister"]}`,
			Explanation: "She replaces one female person.",
			Points:      10,
		},
		{
			ID: "a1-u1-l1-e5", LessonID: "a1-u1-l1", OrderIndex: 5,
			Type:        model.ExerciseTypeGuessTheWord,
			Prompt:      "Type the missing pronoun.",
			PayloadJSON: `{"targetWord":"HE","clue":"___ is my brother (Carlos)","hintFirst":"H","hintTip":"Used for a male."}`,
			Explanation: "The missing pronoun is 'He'.", Points: 10,
		},
	}

	mockStore := &MockLearningStore{
		LoadLessonFunc: func(ctx context.Context, lessonID string) (*model.LessonRow, []model.ExerciseRow, error) {
			return lesson, exercises, nil
		},
	}

	handler := NewLearningHandler(mockStore)
	req := withTrustedUser(httptest.NewRequest(http.MethodGet, "/api/learning/lessons/a1-u1-l1", nil), learningTestUser("student"))
	req.SetPathValue("lessonId", "a1-u1-l1")
	rr := httptest.NewRecorder()
	handler.GetLesson(rr, req)

	AssertStatus(t, rr, http.StatusOK)

	var detail model.LessonDetail
	if err := DecodeJSON(rr, &detail); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if detail.ID != "a1-u1-l1" || detail.XPReward != 50 {
		t.Errorf("unexpected lesson detail: %+v", detail)
	}
	if len(detail.TheoryCards) != 1 || detail.TheoryCards[0].Pronoun != "I" {
		t.Errorf("unexpected theory cards: %+v", detail.TheoryCards)
	}
	if len(detail.Exercises) != 2 {
		t.Fatalf("expected 2 exercises, got %d", len(detail.Exercises))
	}

	// FR-005: no answer keys or grading data in the student-facing payload.
	body := rr.Body.String()
	for _, forbidden := range []string{"correctOrder", "targetWord", "correctIndex"} {
		if strings.Contains(body, forbidden) {
			t.Errorf("response leaks answer key %q", forbidden)
		}
	}
	for _, ex := range detail.Exercises {
		payload := string(ex.Payload)
		if ex.Type == model.ExerciseTypeDragDropSentence && strings.Contains(payload, "pronoun") {
			t.Errorf("drag-drop payload leaks grading data: %s", payload)
		}
		if ex.Type == model.ExerciseTypeGuessTheWord && strings.Contains(payload, "targetWord") {
			t.Errorf("guess payload leaks targetWord: %s", payload)
		}
	}
}

func TestLearningHandler_GetLesson_NotFound(t *testing.T) {
	mockStore := &MockLearningStore{
		LoadLessonFunc: func(ctx context.Context, lessonID string) (*model.LessonRow, []model.ExerciseRow, error) {
			return nil, nil, fmt.Errorf("lesson %s: %w", lessonID, sql.ErrNoRows)
		},
	}

	handler := NewLearningHandler(mockStore)
	req := withTrustedUser(httptest.NewRequest(http.MethodGet, "/api/learning/lessons/nope", nil), learningTestUser("student"))
	req.SetPathValue("lessonId", "nope")
	rr := httptest.NewRecorder()
	handler.GetLesson(rr, req)

	AssertStatus(t, rr, http.StatusNotFound)
}

func TestLearningHandler_SubmitAttempt_Success(t *testing.T) {
	var captured model.SubmissionRow
	recorded := false
	mockStore := &MockLearningStore{
		GetExerciseFunc: func(ctx context.Context, exerciseID string) (*model.ExerciseRow, error) {
			return seededGuessExercise(), nil
		},
		RecordSubmissionFunc: func(ctx context.Context, submission model.SubmissionRow) error {
			captured, recorded = submission, true
			return nil
		},
	}

	handler := NewLearningHandler(mockStore)
	req := withTrustedUser(httptest.NewRequest(http.MethodPost,
		"/api/learning/exercises/a1-u1-l1-e5/submit",
		strings.NewReader(`{"answer":"he"}`)), learningTestUser("student"))
	req.SetPathValue("exerciseId", "a1-u1-l1-e5")
	rr := httptest.NewRecorder()
	handler.SubmitAttempt(rr, req)

	AssertStatus(t, rr, http.StatusOK)

	var result model.SubmitResult
	if err := DecodeJSON(rr, &result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	// FR-006: pinned result fields; grading is case-insensitive server-side.
	if !result.Correct {
		t.Error("expected correct=true for 'he' against HE")
	}
	if result.PointsEarned != 10 {
		t.Errorf("expected 10 points, got %d", result.PointsEarned)
	}
	if result.Explanation == "" {
		t.Error("expected a non-empty explanation")
	}
	if !strings.Contains(string(result.CorrectAnswer), "HE") {
		t.Errorf("expected correctAnswer to reveal HE, got %s", result.CorrectAnswer)
	}

	// The graded submission is persisted with the trusted identity.
	if !recorded {
		t.Fatal("expected the submission to be persisted")
	}
	if captured.UserID != "student-1" || captured.LessonID != "a1-u1-l1" || captured.ExerciseID != "a1-u1-l1-e5" {
		t.Errorf("unexpected submission identity: %+v", captured)
	}
	if !captured.Correct || captured.PointsEarned != 10 {
		t.Errorf("unexpected persisted grading: %+v", captured)
	}
	if captured.SubmittedAt == "" {
		t.Error("expected submitted_at to be set")
	}
}

func TestLearningHandler_SubmitAttempt_Duplicate(t *testing.T) {
	mockStore := &MockLearningStore{
		GetExerciseFunc: func(ctx context.Context, exerciseID string) (*model.ExerciseRow, error) {
			return seededGuessExercise(), nil
		},
		RecordSubmissionFunc: func(ctx context.Context, submission model.SubmissionRow) error {
			return store.ErrDuplicateSubmission
		},
	}

	handler := NewLearningHandler(mockStore)
	req := withTrustedUser(httptest.NewRequest(http.MethodPost,
		"/api/learning/exercises/a1-u1-l1-e5/submit",
		strings.NewReader(`{"answer":"he"}`)), learningTestUser("student"))
	req.SetPathValue("exerciseId", "a1-u1-l1-e5")
	rr := httptest.NewRecorder()
	handler.SubmitAttempt(rr, req)

	AssertStatus(t, rr, http.StatusConflict)
}

func TestLearningHandler_SubmitAttempt_MalformedAnswer(t *testing.T) {
	recorded := false
	mockStore := &MockLearningStore{
		GetExerciseFunc: func(ctx context.Context, exerciseID string) (*model.ExerciseRow, error) {
			return &model.ExerciseRow{
				ID:          "a1-u1-l1-e1",
				LessonID:    "a1-u1-l1",
				OrderIndex:  1,
				Type:        model.ExerciseTypeDragDropSentence,
				Prompt:      "Build the sentence.",
				PayloadJSON: `{"words":["She","is","my","sister"],"slots":4,"correctOrder":["She","is","my","sister"]}`,
				Explanation: "She replaces one female person.",
				Points:      10,
			}, nil
		},
		RecordSubmissionFunc: func(ctx context.Context, submission model.SubmissionRow) error {
			recorded = true
			return nil
		},
	}

	handler := NewLearningHandler(mockStore)
	// Wrong shape for drag_drop_sentence: missing "slots".
	req := withTrustedUser(httptest.NewRequest(http.MethodPost,
		"/api/learning/exercises/a1-u1-l1-e1/submit",
		strings.NewReader(`{"answer":{"wrong":1}}`)), learningTestUser("student"))
	req.SetPathValue("exerciseId", "a1-u1-l1-e1")
	rr := httptest.NewRecorder()
	handler.SubmitAttempt(rr, req)

	AssertStatus(t, rr, http.StatusBadRequest)
	if recorded {
		t.Error("a malformed answer must never be persisted")
	}
}

func TestLearningHandler_SubmitAttempt_MissingAnswer(t *testing.T) {
	mockStore := &MockLearningStore{
		GetExerciseFunc: func(ctx context.Context, exerciseID string) (*model.ExerciseRow, error) {
			return seededGuessExercise(), nil
		},
	}

	handler := NewLearningHandler(mockStore)
	req := withTrustedUser(httptest.NewRequest(http.MethodPost,
		"/api/learning/exercises/a1-u1-l1-e5/submit",
		strings.NewReader(`{}`)), learningTestUser("student"))
	req.SetPathValue("exerciseId", "a1-u1-l1-e5")
	rr := httptest.NewRecorder()
	handler.SubmitAttempt(rr, req)

	AssertStatus(t, rr, http.StatusBadRequest)
}

func TestLearningHandler_SubmitAttempt_ExerciseNotFound(t *testing.T) {
	mockStore := &MockLearningStore{
		GetExerciseFunc: func(ctx context.Context, exerciseID string) (*model.ExerciseRow, error) {
			return nil, fmt.Errorf("exercise %s: %w", exerciseID, sql.ErrNoRows)
		},
	}

	handler := NewLearningHandler(mockStore)
	req := withTrustedUser(httptest.NewRequest(http.MethodPost,
		"/api/learning/exercises/nope/submit",
		strings.NewReader(`{"answer":"he"}`)), learningTestUser("student"))
	req.SetPathValue("exerciseId", "nope")
	rr := httptest.NewRecorder()
	handler.SubmitAttempt(rr, req)

	AssertStatus(t, rr, http.StatusNotFound)
}

func TestLearningHandler_CompleteLesson_Success(t *testing.T) {
	completedAt := "2026-01-01T00:00:00Z"
	mockStore := &MockLearningStore{
		CompleteLessonFunc: func(ctx context.Context, userID, lessonID string) (model.ProgressSummary, error) {
			return model.ProgressSummary{
				LessonID: lessonID, Status: model.ProgressStatusCompleted,
				Score: 20, XPEarned: 70, CompletedAt: &completedAt,
			}, nil
		},
	}

	handler := NewLearningHandler(mockStore)
	req := withTrustedUser(httptest.NewRequest(http.MethodPost, "/api/learning/lessons/a1-u1-l1/complete", nil), learningTestUser("student"))
	req.SetPathValue("lessonId", "a1-u1-l1")
	rr := httptest.NewRecorder()
	handler.CompleteLesson(rr, req)

	AssertStatus(t, rr, http.StatusOK)

	var summary model.ProgressSummary
	if err := DecodeJSON(rr, &summary); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if summary.Status != model.ProgressStatusCompleted || summary.XPEarned != 70 {
		t.Errorf("unexpected summary: %+v", summary)
	}
}

func TestLearningHandler_CompleteLesson_NotFound(t *testing.T) {
	// The real not-found path: store wraps sql.ErrNoRows.
	mockStore := &MockLearningStore{
		CompleteLessonFunc: func(ctx context.Context, userID, lessonID string) (model.ProgressSummary, error) {
			return model.ProgressSummary{}, fmt.Errorf("lesson %s: %w", lessonID, sql.ErrNoRows)
		},
	}

	handler := NewLearningHandler(mockStore)
	req := withTrustedUser(httptest.NewRequest(http.MethodPost, "/api/learning/lessons/nope/complete", nil), learningTestUser("student"))
	req.SetPathValue("lessonId", "nope")
	rr := httptest.NewRecorder()
	handler.CompleteLesson(rr, req)

	AssertStatus(t, rr, http.StatusNotFound)
}
