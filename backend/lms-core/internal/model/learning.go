package model

import "encoding/json"

// Exercise types (pinned, FR-002). multiple_choice is the fallback type only.
const (
	ExerciseTypeDragDropSentence = "drag_drop_sentence"
	ExerciseTypeMatchingPuzzle   = "matching_puzzle"
	ExerciseTypeGuessTheWord     = "guess_the_word"
	ExerciseTypeMultipleChoice   = "multiple_choice"
)

// Persisted student lesson progress statuses.
const (
	ProgressStatusInProgress = "IN_PROGRESS"
	ProgressStatusCompleted  = "COMPLETED"
)

// TheoryCard is one flashcard in a lesson's theory content
// (lessons.theory_content_json).
type TheoryCard struct {
	Pronoun string `json:"pronoun"`
	Spanish string `json:"spanish"`
	Rule    string `json:"rule"`
	Example string `json:"example"`
}

// Unit is a catalog unit returned by GET /api/learning/units: its lessons in
// order plus the requesting student's completion status per lesson.
type Unit struct {
	ID          string       `json:"id"`
	CefrLevel   string       `json:"cefrLevel"`
	OrderIndex  int          `json:"orderIndex"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Lessons     []UnitLesson `json:"lessons"`
}

// UnitLesson is a lesson entry within a catalog unit, carrying the student's
// persisted progress. Score is null until the first graded submission.
type UnitLesson struct {
	ID         string `json:"id"`
	OrderIndex int    `json:"orderIndex"`
	Title      string `json:"title"`
	XPReward   int    `json:"xpReward"`
	Completed  bool   `json:"completed"`
	Score      *int   `json:"score"`
}

// LessonDetail is the GET /api/learning/lessons/{lessonId} response: theory
// content and exercises in seeded order. Answer keys and grading data are
// stripped (LessonExercise carries no explanation or correct answers).
type LessonDetail struct {
	ID          string           `json:"id"`
	Title       string           `json:"title"`
	XPReward    int              `json:"xpReward"`
	TheoryCards []TheoryCard     `json:"theoryCards"`
	Exercises   []LessonExercise `json:"exercises"`
}

// LessonExercise is a student-facing exercise without answer keys. Payload is
// the type-specific content with answer keys stripped by the handler.
type LessonExercise struct {
	ID         string          `json:"id"`
	OrderIndex int             `json:"orderIndex"`
	Type       string          `json:"type"`
	Prompt     string          `json:"prompt"`
	Payload    json.RawMessage `json:"payload"`
	Points     int             `json:"points"`
}

// SubmitRequest is the POST /api/learning/exercises/{exerciseId}/submit
// envelope: { "answer": <per-type payload> }. Unknown envelope fields are
// rejected; the per-type answer shape is validated by the grader.
type SubmitRequest struct {
	Answer json.RawMessage `json:"answer"`
}

// SubmitResult is the pinned submit response (FR-006): correct, explanation,
// correctAnswer, pointsEarned. Explanation is returned on every submission,
// right or wrong; correctAnswer is revealed only after grading (FR-005).
type SubmitResult struct {
	Correct       bool            `json:"correct"`
	Explanation   string          `json:"explanation"`
	CorrectAnswer json.RawMessage `json:"correctAnswer"`
	PointsEarned  int             `json:"pointsEarned"`
}

// ProgressSummary is the POST /api/learning/lessons/{lessonId}/complete
// response: the student's updated progress for the lesson. CompletedAt is
// null while the lesson is still IN_PROGRESS.
type ProgressSummary struct {
	LessonID    string  `json:"lessonId"`
	Status      string  `json:"status"`
	Score       int     `json:"score"`
	XPEarned    int     `json:"xpEarned"`
	CompletedAt *string `json:"completedAt"`
}

// UnitRow is a raw `units` table row.
type UnitRow struct {
	ID          string
	CefrLevel   string
	OrderIndex  int
	Title       string
	Description string
}

// LessonRow is a raw `lessons` table row. TheoryContentJSON holds the
// theory-card array; consumers decode it into []TheoryCard.
type LessonRow struct {
	ID                string
	UnitID            string
	OrderIndex        int
	Title             string
	TheoryContentJSON string
	XPReward          int
}

// ExerciseRow is a raw `exercises` table row. PayloadJSON contains the answer
// key and must never be sent to the browser (FR-005).
type ExerciseRow struct {
	ID          string
	LessonID    string
	OrderIndex  int
	Type        string
	Prompt      string
	PayloadJSON string
	Explanation string
	Points      int
}

// ProgressRow is a raw `student_lesson_progress` table row. CompletedAt is
// nil while the lesson is IN_PROGRESS.
type ProgressRow struct {
	UserID      string
	LessonID    string
	Status      string
	Score       int
	XPEarned    int
	CompletedAt *string
}

// SubmissionRow is a raw `exercise_submissions` table row (append-only;
// insert never update/delete).
type SubmissionRow struct {
	ID           int64
	UserID       string
	LessonID     string
	ExerciseID   string
	AnswerJSON   string
	Correct      bool
	PointsEarned int
	SubmittedAt  string
}
