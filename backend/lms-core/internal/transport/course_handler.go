package transport

import (
	"log/slog"
	"net/http"

	"lms-app/backend/lms-core/internal/model"
	"lms-app/backend/lms-core/internal/store"
)

// CourseHandler serves curriculum endpoints (courses, units).
type CourseHandler struct {
	courseStore store.CourseStoreInterface
}

func NewCourseHandler(courseStore store.CourseStoreInterface) *CourseHandler {
	return &CourseHandler{
		courseStore: courseStore,
	}
}

// GetCourses handles GET /api/lms/courses: courses matching the student's CEFR level.
func (h *CourseHandler) GetCourses(w http.ResponseWriter, r *http.Request) {
	user, ok := GetTrustedUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	courses, err := h.courseStore.ListCoursesByLevel(r.Context(), user.CEFRLevel)
	if err != nil {
		slog.Error("error listing courses", "error", err, "user_id", user.ID, "level", user.CEFRLevel)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, model.CoursesResponse{
		UserID:       user.ID,
		CurrentLevel: user.CEFRLevel,
		Courses:      courses,
	})
}

// GetCourse handles GET /api/lms/courses/{code}: course detail with ordered units.
func (h *CourseHandler) GetCourse(w http.ResponseWriter, r *http.Request) {
	user, ok := GetTrustedUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	code := r.PathValue("code")

	detail, err := h.courseStore.GetCourseByCode(r.Context(), code)
	if err != nil {
		slog.Error("error fetching course", "error", err, "user_id", user.ID, "code", code)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if detail == nil {
		writeError(w, http.StatusNotFound, "course not found")
		return
	}

	writeJSON(w, http.StatusOK, model.CourseDetailResponse{
		UserID: user.ID,
		Course: *detail,
	})
}
