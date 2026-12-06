package store

import (
	"context"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// TestCourseStore_ListCoursesByLevel tests that ListCoursesByLevel returns
// only courses matching the given CEFR level, seeded by migrations.
func TestCourseStore_ListCoursesByLevel(t *testing.T) {
	ctx := context.Background()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := NewSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	if err := RunMigrations(ctx, db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	store := NewCourseStore(db)

	courses, err := store.ListCoursesByLevel(ctx, "A1")
	if err != nil {
		t.Fatalf("ListCoursesByLevel failed: %v", err)
	}

	if len(courses) != 1 {
		t.Fatalf("expected 1 course for A1, got %d", len(courses))
	}

	course := courses[0]
	if course.Code != "ENGLISH-A1" {
		t.Errorf("expected course code 'ENGLISH-A1', got '%s'", course.Code)
	}
	if course.Language != "en" {
		t.Errorf("expected language 'en', got '%s'", course.Language)
	}
	if course.CEFRLevel != "A1" {
		t.Errorf("expected cefr_level 'A1', got '%s'", course.CEFRLevel)
	}
	if course.Title == "" {
		t.Error("course title should not be empty")
	}
	if course.Description == "" {
		t.Error("course description should not be empty")
	}
	if course.UnitCount != 1 {
		t.Errorf("expected 1 unit (Unit 1 seed only), got %d", course.UnitCount)
	}
}

// TestCourseStore_ListCoursesByLevel_NoMatch verifies an empty result for a
// level with no seeded course.
func TestCourseStore_ListCoursesByLevel_NoMatch(t *testing.T) {
	ctx := context.Background()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := NewSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	if err := RunMigrations(ctx, db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	store := NewCourseStore(db)

	courses, err := store.ListCoursesByLevel(ctx, "C2")
	if err != nil {
		t.Fatalf("ListCoursesByLevel failed: %v", err)
	}
	if len(courses) != 0 {
		t.Errorf("expected 0 courses for C2, got %d", len(courses))
	}
}

// TestCourseStore_GetCourseByCode tests course detail retrieval with ordered
// units and lesson counts.
func TestCourseStore_GetCourseByCode(t *testing.T) {
	ctx := context.Background()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := NewSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	if err := RunMigrations(ctx, db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	store := NewCourseStore(db)

	detail, err := store.GetCourseByCode(ctx, "ENGLISH-A1")
	if err != nil {
		t.Fatalf("GetCourseByCode failed: %v", err)
	}
	if detail == nil {
		t.Fatal("expected course detail, got nil")
	}

	if detail.Code != "ENGLISH-A1" {
		t.Errorf("expected code 'ENGLISH-A1', got '%s'", detail.Code)
	}
	if detail.UnitCount != 1 {
		t.Errorf("expected unit_count 1, got %d", detail.UnitCount)
	}

	if len(detail.Units) != 1 {
		t.Fatalf("expected 1 unit, got %d", len(detail.Units))
	}

	unit := detail.Units[0]
	if unit.ID == "" {
		t.Error("unit ID should not be empty")
	}
	if unit.OrderIndex != 1 {
		t.Errorf("expected unit order_index 1, got %d", unit.OrderIndex)
	}
	if unit.Title == "" {
		t.Error("unit title should not be empty")
	}
	if unit.Description == "" {
		t.Error("unit description should not be empty")
	}
	if unit.LessonCount != 4 {
		t.Errorf("expected 4 lessons in Unit 1, got %d", unit.LessonCount)
	}
}

// TestCourseStore_GetCourseByCode_UnitsOrdered verifies units come back in
// order_index ascending order.
func TestCourseStore_GetCourseByCode_UnitsOrdered(t *testing.T) {
	ctx := context.Background()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := NewSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	if err := RunMigrations(ctx, db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	store := NewCourseStore(db)

	detail, err := store.GetCourseByCode(ctx, "ENGLISH-A1")
	if err != nil {
		t.Fatalf("GetCourseByCode failed: %v", err)
	}
	if detail == nil {
		t.Fatal("expected course detail, got nil")
	}

	for i := 1; i < len(detail.Units); i++ {
		if detail.Units[i].OrderIndex <= detail.Units[i-1].OrderIndex {
			t.Errorf("units not ordered: %d comes before %d",
				detail.Units[i-1].OrderIndex, detail.Units[i].OrderIndex)
		}
	}
}

// TestCourseStore_GetCourseByCode_NotFound verifies nil is returned (not an
// error) when the course code does not exist.
func TestCourseStore_GetCourseByCode_NotFound(t *testing.T) {
	ctx := context.Background()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := NewSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	if err := RunMigrations(ctx, db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	store := NewCourseStore(db)

	detail, err := store.GetCourseByCode(ctx, "DOES-NOT-EXIST")
	if err != nil {
		t.Fatalf("GetCourseByCode failed: %v", err)
	}
	if detail != nil {
		t.Errorf("expected nil detail for unknown course, got %+v", detail)
	}
}

// TestCourseStore_ContextCancellation verifies errors propagate on cancelled contexts.
func TestCourseStore_ContextCancellation(t *testing.T) {
	ctx := context.Background()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := NewSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	if err := RunMigrations(ctx, db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	store := NewCourseStore(db)

	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()

	if _, err := store.ListCoursesByLevel(cancelledCtx, "A1"); err == nil {
		t.Error("expected error from cancelled context in ListCoursesByLevel, got nil")
	}
	if _, err := store.GetCourseByCode(cancelledCtx, "ENGLISH-A1"); err == nil {
		t.Error("expected error from cancelled context in GetCourseByCode, got nil")
	}
}
