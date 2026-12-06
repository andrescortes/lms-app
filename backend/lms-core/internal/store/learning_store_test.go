package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"lms-app/backend/lms-core/internal/model"

	_ "modernc.org/sqlite"
)

func newTestLearningStore(t *testing.T) (*LearningStore, *sql.DB) {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := NewSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("NewSQLiteDB failed: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	ctx := context.Background()
	if err := RunMigrations(ctx, db); err != nil {
		t.Fatalf("RunMigrations failed: %v", err)
	}

	return NewLearningStore(db), db
}

func TestLearningStore_LoadUnitsWithProgress(t *testing.T) {
	ctx := context.Background()
	s, _ := newTestLearningStore(t)

	units, err := s.LoadUnitsWithProgress(ctx, "student-1", "A1")
	if err != nil {
		t.Fatalf("LoadUnitsWithProgress failed: %v", err)
	}
	if len(units) != 1 {
		t.Fatalf("expected 1 unit, got %d", len(units))
	}

	unit := units[0]
	if unit.ID != "a1-u1" || unit.Title != "Subject Pronouns" || unit.CefrLevel != "A1" {
		t.Errorf("unexpected unit: %+v", unit)
	}
	if len(unit.Lessons) != 2 {
		t.Fatalf("expected 2 lessons, got %d", len(unit.Lessons))
	}
	if unit.Lessons[0].ID != "a1-u1-l1" || unit.Lessons[0].XPReward != 50 {
		t.Errorf("unexpected first lesson: %+v", unit.Lessons[0])
	}
	if unit.Lessons[1].ID != "a1-u1-l2" || unit.Lessons[1].XPReward != 75 {
		t.Errorf("unexpected second lesson: %+v", unit.Lessons[1])
	}
	for _, lesson := range unit.Lessons {
		if lesson.Completed {
			t.Errorf("lesson %s should not be completed for a fresh student", lesson.ID)
		}
		if lesson.Score != nil {
			t.Errorf("lesson %s score should be nil before any submission", lesson.ID)
		}
	}

	// A different level returns no units.
	empty, err := s.LoadUnitsWithProgress(ctx, "student-1", "B2")
	if err != nil {
		t.Fatalf("LoadUnitsWithProgress(B2) failed: %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("expected 0 units for B2, got %d", len(empty))
	}
}

func TestLearningStore_LoadLesson(t *testing.T) {
	ctx := context.Background()
	s, _ := newTestLearningStore(t)

	lesson, exercises, err := s.LoadLesson(ctx, "a1-u1-l1")
	if err != nil {
		t.Fatalf("LoadLesson failed: %v", err)
	}
	if lesson.ID != "a1-u1-l1" || lesson.XPReward != 50 {
		t.Errorf("unexpected lesson: %+v", lesson)
	}
	if len(exercises) != 6 {
		t.Fatalf("expected 6 exercises, got %d", len(exercises))
	}
	for i, ex := range exercises {
		if ex.OrderIndex != i+1 {
			t.Errorf("exercise %d has order_index %d, expected seeded order", i, ex.OrderIndex)
		}
		if ex.PayloadJSON == "" || ex.Explanation == "" {
			t.Errorf("exercise %s missing payload or explanation", ex.ID)
		}
	}

	// Unknown lesson maps to sql.ErrNoRows for the handler's 404.
	_, _, err = s.LoadLesson(ctx, "no-such-lesson")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows for unknown lesson, got %v", err)
	}
}

func TestLearningStore_GetExercise(t *testing.T) {
	ctx := context.Background()
	s, _ := newTestLearningStore(t)

	ex, err := s.GetExercise(ctx, "a1-u1-l1-e1")
	if err != nil {
		t.Fatalf("GetExercise failed: %v", err)
	}
	if ex.LessonID != "a1-u1-l1" || ex.PayloadJSON == "" {
		t.Errorf("unexpected exercise: %+v", ex)
	}

	_, err = s.GetExercise(ctx, "no-such-exercise")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows for unknown exercise, got %v", err)
	}
}

func TestLearningStore_RecordSubmission(t *testing.T) {
	ctx := context.Background()
	s, _ := newTestLearningStore(t)

	sub := model.SubmissionRow{
		UserID:       "student-1",
		LessonID:     "a1-u1-l1",
		ExerciseID:   "a1-u1-l1-e1",
		AnswerJSON:   `{"slots":["I","am"]}`,
		Correct:      true,
		PointsEarned: 10,
		SubmittedAt:  "2026-01-01T00:00:00Z",
	}
	if err := s.RecordSubmission(ctx, sub); err != nil {
		t.Fatalf("RecordSubmission failed: %v", err)
	}

	// The catalog now shows a score for the lesson (sum of graded points).
	units, err := s.LoadUnitsWithProgress(ctx, "student-1", "A1")
	if err != nil {
		t.Fatalf("LoadUnitsWithProgress failed: %v", err)
	}
	score := units[0].Lessons[0].Score
	if score == nil || *score != 10 {
		t.Errorf("expected score 10 after one submission, got %v", score)
	}
	if units[0].Lessons[0].Completed {
		t.Error("lesson should still be IN_PROGRESS, not completed")
	}

	// A second submission for the same (user, exercise) is a conflict.
	err = s.RecordSubmission(ctx, sub)
	if !errors.Is(err, ErrDuplicateSubmission) {
		t.Errorf("expected ErrDuplicateSubmission, got %v", err)
	}

	// The append-only table keeps exactly one row for the pair.
	var count int
	db := s.db
	if err := db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM exercise_submissions WHERE user_id = ? AND exercise_id = ?",
		sub.UserID, sub.ExerciseID).Scan(&count); err != nil {
		t.Fatalf("count failed: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 submission row, got %d", count)
	}
}

func TestLearningStore_CompleteLesson(t *testing.T) {
	ctx := context.Background()
	s, _ := newTestLearningStore(t)

	sub := model.SubmissionRow{
		UserID:       "student-1",
		LessonID:     "a1-u1-l1",
		ExerciseID:   "a1-u1-l1-e1",
		AnswerJSON:   `{"slots":["I","am"]}`,
		Correct:      true,
		PointsEarned: 10,
		SubmittedAt:  "2026-01-01T00:00:00Z",
	}
	if err := s.RecordSubmission(ctx, sub); err != nil {
		t.Fatalf("RecordSubmission failed: %v", err)
	}

	summary, err := s.CompleteLesson(ctx, "student-1", "a1-u1-l1")
	if err != nil {
		t.Fatalf("CompleteLesson failed: %v", err)
	}
	if summary.Status != model.ProgressStatusCompleted {
		t.Errorf("expected COMPLETED, got %s", summary.Status)
	}
	if summary.Score != 10 {
		t.Errorf("expected score 10, got %d", summary.Score)
	}
	if summary.XPEarned != 60 {
		t.Errorf("expected xp 60 (10 points + 50 reward), got %d", summary.XPEarned)
	}
	if summary.CompletedAt == nil {
		t.Error("expected completed_at to be stamped")
	}

	// Completing again is idempotent: XP is not re-awarded.
	again, err := s.CompleteLesson(ctx, "student-1", "a1-u1-l1")
	if err != nil {
		t.Fatalf("second CompleteLesson failed: %v", err)
	}
	if again.XPEarned != 60 {
		t.Errorf("expected xp to stay 60 after re-completion, got %d", again.XPEarned)
	}
	if again.CompletedAt == nil || *again.CompletedAt != *summary.CompletedAt {
		t.Error("expected completed_at to be unchanged after re-completion")
	}

	// The catalog reflects completion.
	units, err := s.LoadUnitsWithProgress(ctx, "student-1", "A1")
	if err != nil {
		t.Fatalf("LoadUnitsWithProgress failed: %v", err)
	}
	if !units[0].Lessons[0].Completed {
		t.Error("expected lesson marked completed in the catalog")
	}

	// Unknown lesson maps to sql.ErrNoRows.
	_, err = s.CompleteLesson(ctx, "student-1", "no-such-lesson")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows for unknown lesson, got %v", err)
	}
}

func TestLearningStore_PartialProgressPersists(t *testing.T) {
	ctx := context.Background()
	s, _ := newTestLearningStore(t)

	// One submission, no completion: a fresh session sees the prior progress.
	sub := model.SubmissionRow{
		UserID:       "student-2",
		LessonID:     "a1-u1-l1",
		ExerciseID:   "a1-u1-l1-e1",
		AnswerJSON:   `{"slots":["You","are"]}`,
		Correct:      false,
		PointsEarned: 0,
		SubmittedAt:  "2026-01-01T00:00:00Z",
	}
	if err := s.RecordSubmission(ctx, sub); err != nil {
		t.Fatalf("RecordSubmission failed: %v", err)
	}

	units, err := s.LoadUnitsWithProgress(ctx, "student-2", "A1")
	if err != nil {
		t.Fatalf("LoadUnitsWithProgress failed: %v", err)
	}
	if units[0].Lessons[0].Completed {
		t.Error("abandoned lesson must not show as completed")
	}

	summary, err := s.CompleteLesson(ctx, "student-2", "a1-u1-l1")
	if err != nil {
		t.Fatalf("CompleteLesson failed: %v", err)
	}
	if summary.XPEarned != 50 {
		t.Errorf("expected xp 50 (0 points + 50 reward), got %d", summary.XPEarned)
	}
}
