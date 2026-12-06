package transport

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lms-app/backend/lms-core/internal/model"
	"lms-app/backend/lms-core/internal/store"

	_ "modernc.org/sqlite"
)

// TestIntegration_FullStack tests the complete flow from HTTP request to database.
func TestIntegration_FullStack(t *testing.T) {
	// Setup real database
	tmpDir := t.TempDir()
	dbPath := tmpDir + "/test.db"

	db, err := store.NewSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create database: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := store.RunMigrations(ctx, db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	// Setup all layers
	levelStore := store.NewLevelStore(db)
	learningStore := store.NewLearningStore(db)
	healthHandler := NewHealthHandler(db)
	levelHandler := NewLevelHandler(levelStore)
	learningHandler := NewLearningHandler(learningStore)
	router := NewRouter(healthHandler, levelHandler, learningHandler)

	// Test health endpoint
	t.Run("HealthCheck", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		AssertStatus(t, rr, http.StatusOK)

		var response HealthResponse
		if err := DecodeJSON(rr, &response); err != nil {
			t.Fatalf("health check: failed to decode response: %v", err)
		}

		if response.Status != "ok" {
			t.Errorf("health check: expected status 'ok', got '%s'", response.Status)
		}
		if response.Database != "connected" {
			t.Errorf("health check: expected database 'connected', got '%s'", response.Database)
		}
	})

	// Test levels endpoint
	t.Run("GetLevels", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/lms/levels", nil)
		req.Header.Set("X-User-ID", "integration-user-123")
		req.Header.Set("X-User-Role", "student")
		req.Header.Set("X-User-Level", "B2")
		req.Header.Set("X-User-Email", "integration@example.com")

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		AssertStatus(t, rr, http.StatusOK)

		var response model.LevelsResponse
		if err := DecodeJSON(rr, &response); err != nil {
			t.Fatalf("get levels: failed to decode response: %v", err)
		}

		if response.UserID != "integration-user-123" {
			t.Errorf("get levels: expected UserID 'integration-user-123', got '%s'", response.UserID)
		}
		if response.CurrentLevel != "B2" {
			t.Errorf("get levels: expected CurrentLevel 'B2', got '%s'", response.CurrentLevel)
		}
		if len(response.Levels) != 6 {
			t.Errorf("get levels: expected 6 levels, got %d", len(response.Levels))
		}

		// Verify level enrichment logic
		// B2 has rank_order 4, so A1, A2, B1, B2 should be unlocked
		expectedUnlocked := map[string]bool{
			"A1": true, "A2": true, "B1": true, "B2": true, "C1": false, "C2": false,
		}
		for _, level := range response.Levels {
			if level.Unlocked != expectedUnlocked[level.Code] {
				t.Errorf("get levels: level %s unlocked=%v, expected %v", level.Code, level.Unlocked, expectedUnlocked[level.Code])
			}
			if level.IsCurrent != (level.Code == "B2") {
				t.Errorf("get levels: level %s IsCurrent=%v, expected %v", level.Code, level.IsCurrent, level.Code == "B2")
			}
		}
	})

	// Test levels endpoint with default level
	t.Run("GetLevels_DefaultLevel", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/lms/levels", nil)
		req.Header.Set("X-User-ID", "integration-user-456")
		// No X-User-Level header

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		AssertStatus(t, rr, http.StatusOK)

		var response model.LevelsResponse
		if err := DecodeJSON(rr, &response); err != nil {
			t.Fatalf("get levels default: failed to decode response: %v", err)
		}

		if response.CurrentLevel != "A1" {
			t.Errorf("get levels default: expected CurrentLevel 'A1', got '%s'", response.CurrentLevel)
		}
	})

	// Test unauthorized access
	t.Run("Unauthorized", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/lms/levels", nil)
		// No headers

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		AssertStatus(t, rr, http.StatusUnauthorized)
	})
}

// TestIntegration_ConcurrentRequests tests concurrent access to the levels endpoint.
func TestIntegration_ConcurrentRequests(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := tmpDir + "/test.db"

	db, err := store.NewSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create database: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := store.RunMigrations(ctx, db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	levelStore := store.NewLevelStore(db)
	learningStore := store.NewLearningStore(db)
	healthHandler := NewHealthHandler(db)
	levelHandler := NewLevelHandler(levelStore)
	learningHandler := NewLearningHandler(learningStore)
	router := NewRouter(healthHandler, levelHandler, learningHandler)

	const numRequests = 10
	done := make(chan struct {
		code int
		err  error
	}, numRequests)

	for i := 0; i < numRequests; i++ {
		go func(userID string) {
			req := httptest.NewRequest(http.MethodGet, "/api/lms/levels", nil)
			req.Header.Set("X-User-ID", userID)
			req.Header.Set("X-User-Level", "A1")

			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)

			done <- struct {
				code int
				err  error
			}{code: rr.Code}
		}("user-" + string(rune('0'+i)))
	}

	for i := 0; i < numRequests; i++ {
		result := <-done
		if result.err != nil {
			t.Errorf("request %d failed: %v", i, result.err)
		}
		if result.code != http.StatusOK {
			t.Errorf("request %d: expected status %d, got %d", i, http.StatusOK, result.code)
		}
	}
}

// TestIntegration_DatabaseFailure tests behavior when database is unavailable.
func TestIntegration_DatabaseFailure(t *testing.T) {
	// Create a handler with a closed database
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}
	db.Close() // Close immediately to simulate failure

	healthHandler := NewHealthHandler(db)
	levelHandler := NewLevelHandler(nil)
	router := NewRouter(healthHandler, levelHandler, NewLearningHandler(nil))

	// Health check should return degraded
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	AssertStatus(t, rr, http.StatusServiceUnavailable)

	var response HealthResponse
	if err := DecodeJSON(rr, &response); err != nil {
		t.Fatalf("health check: failed to decode response: %v", err)
	}

	if response.Status != "degraded" {
		t.Errorf("health check: expected status 'degraded', got '%s'", response.Status)
	}
	if response.Database != "disconnected" {
		t.Errorf("health check: expected database 'disconnected', got '%s'", response.Database)
	}
}

// newLearningIntegrationRouter builds the real router over a temp SQLite DB
// with migrations applied (levels + learning schema + A1 Unit 1 seed).
func newLearningIntegrationRouter(t *testing.T) http.Handler {
	t.Helper()

	tmpDir := t.TempDir()
	dbPath := tmpDir + "/test.db"

	db, err := store.NewSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	ctx := context.Background()
	if err := store.RunMigrations(ctx, db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	learningStore := store.NewLearningStore(db)
	learningHandler := NewLearningHandler(learningStore)
	return NewRouter(
		NewHealthHandler(db),
		NewLevelHandler(store.NewLevelStore(db)),
		learningHandler,
	)
}

// learningStudentRequest builds a request carrying the gateway's trusted
// student identity headers (FR-009: identity comes from headers only).
func learningStudentRequest(method, path, body string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("X-User-ID", "it-student-1")
	req.Header.Set("X-User-Role", "student")
	req.Header.Set("X-User-Level", "A1")
	return req
}

// TestIntegration_LearningFlow exercises the four pinned learning endpoints
// end to end through the real router, store, and graders against the seeded
// A1 Unit 1 content (FR-010).
func TestIntegration_LearningFlow(t *testing.T) {
	router := newLearningIntegrationRouter(t)

	// 1. Catalog: GET /api/learning/units?level=A1
	var units []model.Unit
	t.Run("ListUnits", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodGet, "/api/learning/units?level=A1", ""))

		AssertStatus(t, rr, http.StatusOK)
		if err := DecodeJSON(rr, &units); err != nil {
			t.Fatalf("list units: failed to decode response: %v", err)
		}
		if len(units) != 1 || units[0].ID != "a1-u1" || units[0].Title != "Subject Pronouns" {
			t.Fatalf("list units: unexpected catalog: %+v", units)
		}
		if len(units[0].Lessons) != 2 {
			t.Fatalf("list units: expected 2 lessons, got %d", len(units[0].Lessons))
		}
		for _, lesson := range units[0].Lessons {
			if lesson.Completed {
				t.Errorf("list units: lesson %s should start incomplete", lesson.ID)
			}
			if lesson.Score != nil {
				t.Errorf("list units: lesson %s should start with a null score", lesson.ID)
			}
		}
	})

	// 2. Lesson content: theory cards + six exercises, answer keys stripped.
	t.Run("GetLesson", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodGet, "/api/learning/lessons/a1-u1-l1", ""))

		AssertStatus(t, rr, http.StatusOK)
		var detail model.LessonDetail
		if err := DecodeJSON(rr, &detail); err != nil {
			t.Fatalf("get lesson: failed to decode response: %v", err)
		}
		if detail.ID != "a1-u1-l1" || detail.XPReward != 50 {
			t.Errorf("get lesson: unexpected lesson: %+v", detail)
		}
		if len(detail.TheoryCards) == 0 {
			t.Error("get lesson: expected theory cards")
		}
		if len(detail.Exercises) != 6 {
			t.Fatalf("get lesson: expected 6 exercises, got %d", len(detail.Exercises))
		}
		body := rr.Body.String()
		for _, forbidden := range []string{"correctOrder", "targetWord", "correctIndex"} {
			if strings.Contains(body, forbidden) {
				t.Errorf("get lesson: response leaks answer key %q", forbidden)
			}
		}
		// Matching-puzzle answer keys (pronoun) must not survive stripping;
		// theory cards legitimately use the pronoun field, so check payloads.
		for _, ex := range detail.Exercises {
			if ex.Type == model.ExerciseTypeMatchingPuzzle && strings.Contains(string(ex.Payload), "pronoun") {
				t.Errorf("get lesson: matching payload leaks pronoun answers: %s", ex.Payload)
			}
		}
	})

	// 3. Wrong answer is graded server-side: 200 with correct=false, 0 points,
	//    but an explanation (FR-007).
	t.Run("SubmitWrongAnswer", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodPost,
			"/api/learning/exercises/a1-u1-l1-e2/submit",
			`{"answer":{"slots":["He","am","my","brother"]}}`))

		AssertStatus(t, rr, http.StatusOK)
		var result model.SubmitResult
		if err := DecodeJSON(rr, &result); err != nil {
			t.Fatalf("submit wrong: failed to decode response: %v", err)
		}
		if result.Correct {
			t.Error("submit wrong: expected correct=false")
		}
		if result.PointsEarned != 0 {
			t.Errorf("submit wrong: expected 0 points, got %d", result.PointsEarned)
		}
		if result.Explanation == "" {
			t.Error("submit wrong: expected an explanation even when incorrect")
		}
	})

	// 4. Correct answer: pinned result fields, points awarded (FR-006).
	t.Run("SubmitCorrectAnswer", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodPost,
			"/api/learning/exercises/a1-u1-l1-e5/submit",
			`{"answer":"he"}`))

		AssertStatus(t, rr, http.StatusOK)
		var result model.SubmitResult
		if err := DecodeJSON(rr, &result); err != nil {
			t.Fatalf("submit correct: failed to decode response: %v", err)
		}
		if !result.Correct {
			t.Error("submit correct: expected correct=true for 'he' against HE")
		}
		if result.PointsEarned != 10 {
			t.Errorf("submit correct: expected 10 points, got %d", result.PointsEarned)
		}
		if result.Explanation == "" {
			t.Error("submit correct: expected an explanation")
		}
		if !strings.Contains(string(result.CorrectAnswer), "HE") {
			t.Errorf("submit correct: expected correctAnswer to reveal HE, got %s", result.CorrectAnswer)
		}
	})

	// 5. Duplicate submission for the same exercise and student: 409.
	t.Run("SubmitDuplicate", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodPost,
			"/api/learning/exercises/a1-u1-l1-e5/submit",
			`{"answer":"he"}`))

		AssertStatus(t, rr, http.StatusConflict)
	})

	// 6. Malformed answer for the exercise type: 400, nothing persisted.
	t.Run("SubmitMalformed", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodPost,
			"/api/learning/exercises/a1-u1-l1-e1/submit",
			`{"answer":{"wrong":1}}`))

		AssertStatus(t, rr, http.StatusBadRequest)
	})

	// 7. Unknown ids: 404 for lesson and exercise.
	t.Run("UnknownLesson", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodGet, "/api/learning/lessons/nope", ""))
		AssertStatus(t, rr, http.StatusNotFound)
	})
	t.Run("UnknownExerciseSubmit", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodPost,
			"/api/learning/exercises/nope/submit", `{"answer":"he"}`))
		AssertStatus(t, rr, http.StatusNotFound)
	})

	// 8. Completion: XP awarded once (score 10 + 50 reward), idempotent.
	var firstSummary, secondSummary model.ProgressSummary
	t.Run("CompleteLesson", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodPost, "/api/learning/lessons/a1-u1-l1/complete", ""))

		AssertStatus(t, rr, http.StatusOK)
		if err := DecodeJSON(rr, &firstSummary); err != nil {
			t.Fatalf("complete: failed to decode response: %v", err)
		}
		if firstSummary.Status != model.ProgressStatusCompleted {
			t.Errorf("complete: expected COMPLETED, got %s", firstSummary.Status)
		}
		if firstSummary.Score != 10 {
			t.Errorf("complete: expected score 10, got %d", firstSummary.Score)
		}
		if firstSummary.XPEarned != 60 {
			t.Errorf("complete: expected xp 60 (10 + 50 reward), got %d", firstSummary.XPEarned)
		}
		if firstSummary.CompletedAt == nil {
			t.Error("complete: expected completed_at to be stamped")
		}
	})
	t.Run("CompleteLesson_Idempotent", func(t *testing.T) {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodPost, "/api/learning/lessons/a1-u1-l1/complete", ""))

		AssertStatus(t, rr, http.StatusOK)
		if err := DecodeJSON(rr, &secondSummary); err != nil {
			t.Fatalf("complete again: failed to decode response: %v", err)
		}
		if secondSummary.XPEarned != firstSummary.XPEarned {
			t.Errorf("complete again: XP must not be re-awarded (%d vs %d)", secondSummary.XPEarned, firstSummary.XPEarned)
		}
		if secondSummary.CompletedAt == nil || *secondSummary.CompletedAt != *firstSummary.CompletedAt {
			t.Error("complete again: completed_at must stay unchanged")
		}
	})

	// 9. The catalog now reflects the student's progress.
	t.Run("ProgressVisibleInCatalog", func(t *testing.T) {
		var after []model.Unit
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, learningStudentRequest(http.MethodGet, "/api/learning/units?level=A1", ""))

		AssertStatus(t, rr, http.StatusOK)
		if err := DecodeJSON(rr, &after); err != nil {
			t.Fatalf("catalog after completion: failed to decode response: %v", err)
		}
		lesson := after[0].Lessons[0]
		if !lesson.Completed {
			t.Error("catalog: lesson should now be completed")
		}
		if lesson.Score == nil || *lesson.Score != 10 {
			t.Errorf("catalog: expected score 10, got %v", lesson.Score)
		}
	})

	// 10. Missing trusted identity: 401 on every endpoint (FR-010).
	t.Run("MissingAuth", func(t *testing.T) {
		routes := []struct{ method, path string }{
			{http.MethodGet, "/api/learning/units?level=A1"},
			{http.MethodGet, "/api/learning/lessons/a1-u1-l1"},
			{http.MethodPost, "/api/learning/exercises/a1-u1-l1-e5/submit"},
			{http.MethodPost, "/api/learning/lessons/a1-u1-l1/complete"},
		}
		for _, route := range routes {
			req := httptest.NewRequest(route.method, route.path, strings.NewReader(`{"answer":"he"}`))
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)
			AssertStatus(t, rr, http.StatusUnauthorized)
		}
	})
}