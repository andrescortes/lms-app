package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"lms-app/backend/lms-core/internal/model"
)

func trustedRequest(method, path string, user *TrustedUser) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	if user != nil {
		req = req.WithContext(context.WithValue(req.Context(), trustedUserContextKey, user))
	}
	return req
}

func TestCourseHandler_GetCourses_Success(t *testing.T) {
	mockStore := &MockCourseStore{
		ListCoursesByLevelFunc: func(ctx context.Context, level string) ([]model.Course, error) {
			if level != "A1" {
				t.Errorf("expected level 'A1' passed to store, got '%s'", level)
			}
			return []model.Course{
				{
					Code:        "ENGLISH-A1",
					Title:       "English A1 — Foundations",
					Description: "Start your English journey",
					Language:    "en",
					CEFRLevel:   "A1",
					UnitCount:   1,
				},
			}, nil
		},
	}

	handler := NewCourseHandler(mockStore)

	req := trustedRequest(http.MethodGet, "/api/lms/courses", &TrustedUser{
		ID:        "user-123",
		Role:      "student",
		CEFRLevel: "A1",
	})

	rr := httptest.NewRecorder()
	handler.GetCourses(rr, req)

	AssertStatus(t, rr, http.StatusOK)
	AssertContentType(t, rr, "application/json")

	var response model.CoursesResponse
	if err := DecodeJSON(rr, &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.UserID != "user-123" {
		t.Errorf("expected UserID 'user-123', got '%s'", response.UserID)
	}
	if response.CurrentLevel != "A1" {
		t.Errorf("expected CurrentLevel 'A1', got '%s'", response.CurrentLevel)
	}
	if len(response.Courses) != 1 {
		t.Fatalf("expected 1 course, got %d", len(response.Courses))
	}
	if response.Courses[0].Code != "ENGLISH-A1" {
		t.Errorf("expected course code 'ENGLISH-A1', got '%s'", response.Courses[0].Code)
	}
}

func TestCourseHandler_GetCourses_Empty(t *testing.T) {
	mockStore := &MockCourseStore{
		ListCoursesByLevelFunc: func(ctx context.Context, level string) ([]model.Course, error) {
			return nil, nil
		},
	}

	handler := NewCourseHandler(mockStore)

	req := trustedRequest(http.MethodGet, "/api/lms/courses", &TrustedUser{
		ID:        "user-456",
		CEFRLevel: "C2",
	})

	rr := httptest.NewRecorder()
	handler.GetCourses(rr, req)

	AssertStatus(t, rr, http.StatusOK)

	var response model.CoursesResponse
	if err := DecodeJSON(rr, &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(response.Courses) != 0 {
		t.Errorf("expected 0 courses, got %d", len(response.Courses))
	}
}

func TestCourseHandler_GetCourses_StoreError(t *testing.T) {
	mockStore := &MockCourseStore{
		ListCoursesByLevelFunc: func(ctx context.Context, level string) ([]model.Course, error) {
			return nil, ErrTestStoreError
		},
	}

	handler := NewCourseHandler(mockStore)

	req := trustedRequest(http.MethodGet, "/api/lms/courses", &TrustedUser{
		ID:        "user-123",
		CEFRLevel: "A1",
	})

	rr := httptest.NewRecorder()
	handler.GetCourses(rr, req)

	AssertStatus(t, rr, http.StatusInternalServerError)

	var response ErrorResponse
	if err := DecodeJSON(rr, &response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if response.Error != "internal server error" {
		t.Errorf("expected 'internal server error', got '%s'", response.Error)
	}
}

func TestCourseHandler_GetCourses_MissingUser(t *testing.T) {
	mockStore := &MockCourseStore{}
	handler := NewCourseHandler(mockStore)

	req := trustedRequest(http.MethodGet, "/api/lms/courses", nil)

	rr := httptest.NewRecorder()
	handler.GetCourses(rr, req)

	AssertStatus(t, rr, http.StatusUnauthorized)

	var response ErrorResponse
	if err := DecodeJSON(rr, &response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if response.Error != "unauthorized" {
		t.Errorf("expected 'unauthorized', got '%s'", response.Error)
	}
}

func TestCourseHandler_GetCourse_Success(t *testing.T) {
	mockStore := &MockCourseStore{
		GetCourseByCodeFunc: func(ctx context.Context, code string) (*model.CourseDetail, error) {
			if code != "ENGLISH-A1" {
				t.Errorf("expected code 'ENGLISH-A1' passed to store, got '%s'", code)
			}
			return &model.CourseDetail{
				Course: model.Course{
					Code:        "ENGLISH-A1",
					Title:       "English A1 — Foundations",
					Description: "Start your English journey",
					Language:    "en",
					CEFRLevel:   "A1",
					UnitCount:   1,
				},
				Units: []model.CourseUnit{
					{
						ID:          "en-a1-u1",
						Title:       "Unit 1 · Greetings & Introductions",
						Description: "Say hello and introduce yourself",
						OrderIndex:  1,
						LessonCount: 4,
					},
				},
			}, nil
		},
	}

	handler := NewCourseHandler(mockStore)

	req := trustedRequest(http.MethodGet, "/api/lms/courses/ENGLISH-A1", &TrustedUser{
		ID:        "user-123",
		CEFRLevel: "A1",
	})
	req.SetPathValue("code", "ENGLISH-A1")

	rr := httptest.NewRecorder()
	handler.GetCourse(rr, req)

	AssertStatus(t, rr, http.StatusOK)

	var response model.CourseDetailResponse
	if err := DecodeJSON(rr, &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.UserID != "user-123" {
		t.Errorf("expected UserID 'user-123', got '%s'", response.UserID)
	}
	if response.Course.Code != "ENGLISH-A1" {
		t.Errorf("expected course code 'ENGLISH-A1', got '%s'", response.Course.Code)
	}
	if len(response.Course.Units) != 1 {
		t.Fatalf("expected 1 unit, got %d", len(response.Course.Units))
	}
	if response.Course.Units[0].LessonCount != 4 {
		t.Errorf("expected 4 lessons, got %d", response.Course.Units[0].LessonCount)
	}
}

func TestCourseHandler_GetCourse_NotFound(t *testing.T) {
	mockStore := &MockCourseStore{
		GetCourseByCodeFunc: func(ctx context.Context, code string) (*model.CourseDetail, error) {
			return nil, nil
		},
	}

	handler := NewCourseHandler(mockStore)

	req := trustedRequest(http.MethodGet, "/api/lms/courses/UNKNOWN", &TrustedUser{
		ID:        "user-123",
		CEFRLevel: "A1",
	})
	req.SetPathValue("code", "UNKNOWN")

	rr := httptest.NewRecorder()
	handler.GetCourse(rr, req)

	AssertStatus(t, rr, http.StatusNotFound)

	var response ErrorResponse
	if err := DecodeJSON(rr, &response); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if response.Error != "course not found" {
		t.Errorf("expected 'course not found', got '%s'", response.Error)
	}
}

func TestCourseHandler_GetCourse_StoreError(t *testing.T) {
	mockStore := &MockCourseStore{
		GetCourseByCodeFunc: func(ctx context.Context, code string) (*model.CourseDetail, error) {
			return nil, ErrTestStoreError
		},
	}

	handler := NewCourseHandler(mockStore)

	req := trustedRequest(http.MethodGet, "/api/lms/courses/ENGLISH-A1", &TrustedUser{
		ID:        "user-123",
		CEFRLevel: "A1",
	})
	req.SetPathValue("code", "ENGLISH-A1")

	rr := httptest.NewRecorder()
	handler.GetCourse(rr, req)

	AssertStatus(t, rr, http.StatusInternalServerError)
}

func TestCourseHandler_GetCourse_MissingUser(t *testing.T) {
	mockStore := &MockCourseStore{}
	handler := NewCourseHandler(mockStore)

	req := trustedRequest(http.MethodGet, "/api/lms/courses/ENGLISH-A1", nil)
	req.SetPathValue("code", "ENGLISH-A1")

	rr := httptest.NewRecorder()
	handler.GetCourse(rr, req)

	AssertStatus(t, rr, http.StatusUnauthorized)
}
