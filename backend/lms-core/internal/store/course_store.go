package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"lms-app/backend/lms-core/internal/model"
)

// ErrCourseNotFound is returned when no course matches the given code.
var ErrCourseNotFound = errors.New("course not found")

// CourseStore implements CourseStoreInterface against SQLite.
type CourseStore struct {
	db *sql.DB
}

func NewCourseStore(db *sql.DB) *CourseStore {
	return &CourseStore{db: db}
}

// ListCoursesByLevel returns courses targeting the given CEFR level,
// each with its unit count.
func (s *CourseStore) ListCoursesByLevel(ctx context.Context, cefrLevel string) ([]model.Course, error) {
	const query = `
		SELECT c.code, c.title, c.description, c.language, c.cefr_level,
		       (SELECT COUNT(*) FROM units u WHERE u.course_id = c.id) AS unit_count
		FROM courses c
		WHERE c.cefr_level = ?
		ORDER BY c.code ASC
	`

	rows, err := s.db.QueryContext(ctx, query, cefrLevel)
	if err != nil {
		return nil, fmt.Errorf("querying courses by level: %w", err)
	}
	defer rows.Close()

	var courses []model.Course
	for rows.Next() {
		var c model.Course
		if err := rows.Scan(&c.Code, &c.Title, &c.Description, &c.Language, &c.CEFRLevel, &c.UnitCount); err != nil {
			return nil, fmt.Errorf("scanning course row: %w", err)
		}
		courses = append(courses, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating course rows: %w", err)
	}

	return courses, nil
}

// GetCourseByCode returns a course with its ordered units, or
// (nil, nil) when the course code does not exist.
func (s *CourseStore) GetCourseByCode(ctx context.Context, code string) (*model.CourseDetail, error) {
	const courseQuery = `
		SELECT code, title, description, language, cefr_level
		FROM courses
		WHERE code = ?
	`

	var detail model.CourseDetail
	err := s.db.QueryRowContext(ctx, courseQuery, code).Scan(
		&detail.Code, &detail.Title, &detail.Description, &detail.Language, &detail.CEFRLevel,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("querying course by code: %w", err)
	}

	const unitsQuery = `
		SELECT u.id, u.title, u.description, u.order_index,
		       (SELECT COUNT(*) FROM lessons l WHERE l.unit_id = u.id) AS lesson_count
		FROM units u
		WHERE u.course_id = (SELECT id FROM courses WHERE code = ?)
		ORDER BY u.order_index ASC
	`

	rows, err := s.db.QueryContext(ctx, unitsQuery, code)
	if err != nil {
		return nil, fmt.Errorf("querying course units: %w", err)
	}
	defer rows.Close()

	var units []model.CourseUnit
	for rows.Next() {
		var u model.CourseUnit
		if err := rows.Scan(&u.ID, &u.Title, &u.Description, &u.OrderIndex, &u.LessonCount); err != nil {
			return nil, fmt.Errorf("scanning unit row: %w", err)
		}
		units = append(units, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating unit rows: %w", err)
	}

	detail.Units = units
	detail.UnitCount = len(units)
	return &detail, nil
}
