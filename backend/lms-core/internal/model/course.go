package model

// Course represents a language course tied to a CEFR level.
type Course struct {
	Code        string `json:"code"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Language    string `json:"language"`
	CEFRLevel   string `json:"cefr_level"`
	UnitCount   int    `json:"unit_count"`
}

// CourseUnit is a navigable step inside a course.
type CourseUnit struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	OrderIndex  int    `json:"order_index"`
	LessonCount int    `json:"lesson_count"`
}

// CourseDetail is a course enriched with its ordered units.
type CourseDetail struct {
	Course
	Units []CourseUnit `json:"units"`
}

// CoursesResponse is the payload for GET /api/lms/courses.
type CoursesResponse struct {
	UserID       string   `json:"user_id"`
	CurrentLevel string   `json:"current_level"`
	Courses      []Course `json:"courses"`
}

// CourseDetailResponse is the payload for GET /api/lms/courses/{code}.
type CourseDetailResponse struct {
	UserID string       `json:"user_id"`
	Course CourseDetail `json:"course"`
}
