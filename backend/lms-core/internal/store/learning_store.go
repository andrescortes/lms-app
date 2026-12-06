package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"lms-app/backend/lms-core/internal/model"
)

// LearningStore is the SQLite-backed implementation of LearningStoreInterface
// for the CEFR A1 learning module.
type LearningStore struct {
	db *sql.DB
}

func NewLearningStore(db *sql.DB) *LearningStore {
	return &LearningStore{db: db}
}

// Ensure LearningStore implements LearningStoreInterface
var _ LearningStoreInterface = (*LearningStore)(nil)

// LoadUnitsWithProgress returns the catalog units for a CEFR level with their
// lessons in seeded order and the student's persisted progress per lesson.
// Score is nil until the student's first graded submission for the lesson.
func (s *LearningStore) LoadUnitsWithProgress(ctx context.Context, userID, level string) ([]model.Unit, error) {
	const query = `
		SELECT u.id, u.cefr_level, u.order_index, u.title, u.description,
		       l.id, l.order_index, l.title, l.xp_reward,
		       p.status,
		       (SELECT SUM(es.points_earned)
		          FROM exercise_submissions es
		         WHERE es.user_id = ? AND es.lesson_id = l.id) AS score
		  FROM units u
		  JOIN lessons l ON l.unit_id = u.id
		  LEFT JOIN student_lesson_progress p
		    ON p.user_id = ? AND p.lesson_id = l.id
		 WHERE u.cefr_level = ?
		 ORDER BY u.order_index ASC, l.order_index ASC
	`

	rows, err := s.db.QueryContext(ctx, query, userID, userID, level)
	if err != nil {
		return nil, fmt.Errorf("querying learning units: %w", err)
	}
	defer rows.Close()

	var units []model.Unit
	byID := make(map[string]int)
	for rows.Next() {
		var (
			u              model.Unit
			lessonID       string
			lessonOrder    int
			lessonTitle    string
			xpReward       int
			progressStatus sql.NullString
			score          sql.NullInt64
		)
		if err := rows.Scan(&u.ID, &u.CefrLevel, &u.OrderIndex, &u.Title, &u.Description,
			&lessonID, &lessonOrder, &lessonTitle, &xpReward, &progressStatus, &score); err != nil {
			return nil, fmt.Errorf("scanning learning unit row: %w", err)
		}

		idx, ok := byID[u.ID]
		if !ok {
			byID[u.ID] = len(units)
			idx = len(units)
			units = append(units, u)
		}

		lesson := model.UnitLesson{
			ID:         lessonID,
			OrderIndex: lessonOrder,
			Title:      lessonTitle,
			XPReward:   xpReward,
			Completed:  progressStatus.Valid && progressStatus.String == model.ProgressStatusCompleted,
		}
		if score.Valid {
			value := int(score.Int64)
			lesson.Score = &value
		}
		units[idx].Lessons = append(units[idx].Lessons, lesson)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating learning unit rows: %w", err)
	}

	return units, nil
}

// LoadLesson returns the lesson row and its exercises in seeded order.
// Returns sql.ErrNoRows (wrapped) when the lesson does not exist.
func (s *LearningStore) LoadLesson(ctx context.Context, lessonID string) (*model.LessonRow, []model.ExerciseRow, error) {
	const lessonQuery = `
		SELECT id, unit_id, order_index, title, theory_content_json, xp_reward
		  FROM lessons
		 WHERE id = ?
	`

	var lesson model.LessonRow
	err := s.db.QueryRowContext(ctx, lessonQuery, lessonID).Scan(
		&lesson.ID, &lesson.UnitID, &lesson.OrderIndex, &lesson.Title,
		&lesson.TheoryContentJSON, &lesson.XPReward,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, fmt.Errorf("lesson %s: %w", lessonID, sql.ErrNoRows)
		}
		return nil, nil, fmt.Errorf("querying lesson %s: %w", lessonID, err)
	}

	const exerciseQuery = `
		SELECT id, lesson_id, order_index, type, prompt, payload_json, explanation, points
		  FROM exercises
		 WHERE lesson_id = ?
		 ORDER BY order_index ASC
	`

	rows, err := s.db.QueryContext(ctx, exerciseQuery, lessonID)
	if err != nil {
		return nil, nil, fmt.Errorf("querying exercises for lesson %s: %w", lessonID, err)
	}
	defer rows.Close()

	var exercises []model.ExerciseRow
	for rows.Next() {
		var ex model.ExerciseRow
		if err := rows.Scan(&ex.ID, &ex.LessonID, &ex.OrderIndex, &ex.Type,
			&ex.Prompt, &ex.PayloadJSON, &ex.Explanation, &ex.Points); err != nil {
			return nil, nil, fmt.Errorf("scanning exercise row: %w", err)
		}
		exercises = append(exercises, ex)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterating exercise rows: %w", err)
	}

	return &lesson, exercises, nil
}

// GetExercise returns one exercise row by id, including its answer key.
// Returns sql.ErrNoRows (wrapped) when the exercise does not exist.
func (s *LearningStore) GetExercise(ctx context.Context, exerciseID string) (*model.ExerciseRow, error) {
	const query = `
		SELECT id, lesson_id, order_index, type, prompt, payload_json, explanation, points
		  FROM exercises
		 WHERE id = ?
	`

	var ex model.ExerciseRow
	err := s.db.QueryRowContext(ctx, query, exerciseID).Scan(
		&ex.ID, &ex.LessonID, &ex.OrderIndex, &ex.Type,
		&ex.Prompt, &ex.PayloadJSON, &ex.Explanation, &ex.Points,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("exercise %s: %w", exerciseID, sql.ErrNoRows)
		}
		return nil, fmt.Errorf("querying exercise %s: %w", exerciseID, err)
	}

	return &ex, nil
}

// RecordSubmission appends one graded submission in one transaction and moves
// the student's progress row to IN_PROGRESS (partial-lesson abandonment keeps
// what was already submitted). Returns ErrDuplicateSubmission when the
// (user, exercise) pair already has a graded submission.
func (s *LearningStore) RecordSubmission(ctx context.Context, submission model.SubmissionRow) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning submission transaction: %w", err)
	}
	defer tx.Rollback()

	const insertQuery = `
		INSERT INTO exercise_submissions
		    (user_id, lesson_id, exercise_id, answer_json, correct, points_earned, submitted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	if _, err := tx.ExecContext(ctx, insertQuery,
		submission.UserID, submission.LessonID, submission.ExerciseID,
		submission.AnswerJSON, submission.Correct, submission.PointsEarned,
		submission.SubmittedAt,
	); err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateSubmission
		}
		return fmt.Errorf("inserting submission: %w", err)
	}

	const upsertQuery = `
		INSERT INTO student_lesson_progress (user_id, lesson_id, status, score, xp_earned, completed_at)
		VALUES (?, ?, 'IN_PROGRESS', 0, 0, NULL)
		ON CONFLICT(user_id, lesson_id) DO UPDATE SET
		    status = CASE
		                WHEN student_lesson_progress.status = 'COMPLETED'
		                THEN 'COMPLETED'
		                ELSE 'IN_PROGRESS'
		            END
	`
	if _, err := tx.ExecContext(ctx, upsertQuery, submission.UserID, submission.LessonID); err != nil {
		return fmt.Errorf("upserting lesson progress: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing submission transaction: %w", err)
	}

	return nil
}

// CompleteLesson marks the lesson COMPLETED for the student in one
// transaction, awarding the lesson's xp_reward exactly once and stamping
// completed_at. Re-completing an already-COMPLETED lesson is an idempotent
// no-op that returns the current summary without re-awarding XP.
func (s *LearningStore) CompleteLesson(ctx context.Context, userID, lessonID string) (model.ProgressSummary, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.ProgressSummary{}, fmt.Errorf("beginning completion transaction: %w", err)
	}
	defer tx.Rollback()

	var xpReward int
	err = tx.QueryRowContext(ctx, `SELECT xp_reward FROM lessons WHERE id = ?`, lessonID).Scan(&xpReward)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.ProgressSummary{}, fmt.Errorf("lesson %s: %w", lessonID, sql.ErrNoRows)
		}
		return model.ProgressSummary{}, fmt.Errorf("querying lesson %s: %w", lessonID, err)
	}

	// Score is the sum of the student's graded points for the lesson; XP is
	// that score plus the lesson reward, awarded only on the first completion.
	var score int
	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(points_earned), 0)
		  FROM exercise_submissions
		 WHERE user_id = ? AND lesson_id = ?
	`, userID, lessonID).Scan(&score)
	if err != nil {
		return model.ProgressSummary{}, fmt.Errorf("summing submission points: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	const upsertQuery = `
		INSERT INTO student_lesson_progress (user_id, lesson_id, status, score, xp_earned, completed_at)
		VALUES (?, ?, 'COMPLETED', ?, ?, ?)
		ON CONFLICT(user_id, lesson_id) DO UPDATE SET
		    status       = 'COMPLETED',
		    score        = excluded.score,
		    xp_earned    = CASE
		                     WHEN student_lesson_progress.status = 'COMPLETED'
		                     THEN student_lesson_progress.xp_earned
		                     ELSE excluded.xp_earned
		                   END,
		    completed_at = CASE
		                     WHEN student_lesson_progress.completed_at IS NULL
		                     THEN excluded.completed_at
		                     ELSE student_lesson_progress.completed_at
		                   END
	`
	if _, err := tx.ExecContext(ctx, upsertQuery, userID, lessonID, score, score+xpReward, now); err != nil {
		return model.ProgressSummary{}, fmt.Errorf("upserting lesson completion: %w", err)
	}

	summary, err := scanProgress(tx.QueryRowContext(ctx, `
		SELECT lesson_id, status, score, xp_earned, completed_at
		  FROM student_lesson_progress
		 WHERE user_id = ? AND lesson_id = ?
	`, userID, lessonID))
	if err != nil {
		return model.ProgressSummary{}, err
	}

	if err := tx.Commit(); err != nil {
		return model.ProgressSummary{}, fmt.Errorf("committing completion transaction: %w", err)
	}

	return summary, nil
}

func scanProgress(row *sql.Row) (model.ProgressSummary, error) {
	var (
		summary     model.ProgressSummary
		completedAt sql.NullString
	)
	if err := row.Scan(&summary.LessonID, &summary.Status, &summary.Score, &summary.XPEarned, &completedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.ProgressSummary{}, fmt.Errorf("progress row missing: %w", sql.ErrNoRows)
		}
		return model.ProgressSummary{}, fmt.Errorf("scanning progress row: %w", err)
	}
	if completedAt.Valid {
		value := completedAt.String
		summary.CompletedAt = &value
	}
	return summary, nil
}

// isUniqueViolation reports whether err is a SQLite UNIQUE constraint failure
// (the driver reports it as a busy/locked-style message containing the
// constraint text).
func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}
