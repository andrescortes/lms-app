package store

import (
	"context"

	"lms-app/backend/lms-core/internal/model"
)

// LevelStoreInterface defines the contract for level storage operations.
// This allows for mocking in tests and decouples the transport layer from concrete implementations.
type LevelStoreInterface interface {
	ListLevels(ctx context.Context) ([]model.CEFRLevel, error)
}

// CourseStoreInterface defines the contract for course/curriculum storage operations.
type CourseStoreInterface interface {
	ListCoursesByLevel(ctx context.Context, cefrLevel string) ([]model.Course, error)
	GetCourseByCode(ctx context.Context, code string) (*model.CourseDetail, error)
}

// Ensure LevelStore implements LevelStoreInterface
var _ LevelStoreInterface = (*LevelStore)(nil)

// Ensure CourseStore implements CourseStoreInterface
var _ CourseStoreInterface = (*CourseStore)(nil)