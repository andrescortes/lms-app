package store

import (
	"context"
	"errors"

	"lms-app/backend/lms-core/internal/model"
)

// LevelStoreInterface defines the contract for level storage operations.
// This allows for mocking in tests and decouples the transport layer from concrete implementations.
type LevelStoreInterface interface {
	ListLevels(ctx context.Context) ([]model.CEFRLevel, error)
}

// Ensure LevelStore implements LevelStoreInterface
var _ LevelStoreInterface = (*LevelStore)(nil)

// LearningStoreInterface defines the contract for the CEFR A1 learning module
// storage operations: the unit catalog with per-student progress, lesson
// content with ordered exercises, graded submissions, and lesson completion.
// The concrete *LearningStore (over *sql.DB) carries the compile-time
// assertion `var _ LearningStoreInterface = (*LearningStore)(nil)` in this
// file, per the LevelStore pattern above.
//
// Not-found convention: LoadLesson, GetExercise, and CompleteLesson return
// sql.ErrNoRows (possibly wrapped with fmt.Errorf %w) when the referenced
// lesson or exercise does not exist; handlers map that to 404.
type LearningStoreInterface interface {
	// LoadUnitsWithProgress returns the catalog units for a CEFR level with
	// their lessons in seeded order and the student's persisted completion
	// status per lesson (GET /api/learning/units). Score stays nil until the
	// student's first graded submission for the lesson.
	LoadUnitsWithProgress(ctx context.Context, userID, level string) ([]model.Unit, error)

	// LoadLesson returns the lesson row and its exercises in seeded order
	// (GET /api/learning/lessons/{lessonId}). Exercise rows carry the answer
	// key (PayloadJSON, Explanation) and must never be sent to the client;
	// the handler strips grading data from the response (FR-005).
	LoadLesson(ctx context.Context, lessonID string) (*model.LessonRow, []model.ExerciseRow, error)

	// GetExercise returns one exercise row by id, including its answer key,
	// for server-side grading (POST /api/learning/exercises/{exerciseId}/submit).
	GetExercise(ctx context.Context, exerciseID string) (*model.ExerciseRow, error)

	// RecordSubmission appends one graded submission (insert-only; never
	// update/delete). It returns ErrDuplicateSubmission when the
	// (submission.UserID, submission.ExerciseID) pair already has a graded
	// submission: the first graded result stands and is never double-counted.
	RecordSubmission(ctx context.Context, submission model.SubmissionRow) error

	// CompleteLesson marks the lesson COMPLETED for the student in one
	// transaction, awarding the lesson's xp_reward exactly once and stamping
	// completed_at. Re-completing an already-COMPLETED lesson is an idempotent
	// no-op that returns the current summary without re-awarding XP (FR-008).
	CompleteLesson(ctx context.Context, userID, lessonID string) (model.ProgressSummary, error)
}

// ErrDuplicateSubmission is returned by LearningStoreInterface.RecordSubmission
// when the student already has a graded submission for the exercise
// (UNIQUE(user_id, exercise_id)); the handler maps it to 409.
var ErrDuplicateSubmission = errors.New("learning: graded submission already exists for this exercise")