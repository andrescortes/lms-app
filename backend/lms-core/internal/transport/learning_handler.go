package transport

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"lms-app/backend/lms-core/internal/model"
	"lms-app/backend/lms-core/internal/service"
	"lms-app/backend/lms-core/internal/store"
)

// LearningHandler serves the four pinned /api/learning endpoints. Identity
// always comes from the trusted gateway headers (FR-009); request bodies and
// query strings never supply it.
type LearningHandler struct {
	learningStore store.LearningStoreInterface
}

func NewLearningHandler(learningStore store.LearningStoreInterface) *LearningHandler {
	return &LearningHandler{
		learningStore: learningStore,
	}
}

// requireStudent resolves the trusted user and enforces the student role
// (FR-004). It reports whether the handler may proceed; on failure the error
// response is already written.
func (h *LearningHandler) requireStudent(w http.ResponseWriter, r *http.Request) (*TrustedUser, bool) {
	user, ok := GetTrustedUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return nil, false
	}
	if user.Role != "student" {
		writeError(w, http.StatusForbidden, "forbidden")
		return nil, false
	}
	return user, true
}

// ListUnits handles GET /api/learning/units?level=A1. The optional level
// query filters the catalog only; it is validated against A1-C2 and defaults
// to the trusted user's level when absent.
func (h *LearningHandler) ListUnits(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireStudent(w, r)
	if !ok {
		return
	}

	level := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("level")))
	if level == "" {
		level = user.CEFRLevel
	}
	if _, valid := ValidCEFRLVELS[level]; !valid {
		writeError(w, http.StatusBadRequest, "invalid CEFR level: "+level)
		return
	}

	units, err := h.learningStore.LoadUnitsWithProgress(r.Context(), user.ID, level)
	if err != nil {
		slog.Error("error listing learning units", "error", err, "user_id", user.ID)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, units)
}

// GetLesson handles GET /api/learning/lessons/{lessonId}. Theory content and
// exercises are returned in seeded order with answer keys and grading data
// stripped (FR-005).
func (h *LearningHandler) GetLesson(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireStudent(w, r)
	if !ok {
		return
	}

	lessonID := r.PathValue("lessonId")
	lesson, exercises, err := h.learningStore.LoadLesson(r.Context(), lessonID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "lesson not found")
			return
		}
		slog.Error("error loading lesson", "error", err, "user_id", user.ID, "lesson_id", lessonID)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var theoryCards []model.TheoryCard
	if err := json.Unmarshal([]byte(lesson.TheoryContentJSON), &theoryCards); err != nil {
		slog.Error("error decoding theory content", "error", err, "lesson_id", lessonID)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	detail := model.LessonDetail{
		ID:          lesson.ID,
		Title:       lesson.Title,
		XPReward:    lesson.XPReward,
		TheoryCards: theoryCards,
	}
	if detail.TheoryCards == nil {
		detail.TheoryCards = []model.TheoryCard{}
	}

	for _, ex := range exercises {
		payload, err := stripAnswerKey(ex)
		if err != nil {
			slog.Error("error stripping answer key", "error", err, "exercise_id", ex.ID)
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		detail.Exercises = append(detail.Exercises, model.LessonExercise{
			ID:         ex.ID,
			OrderIndex: ex.OrderIndex,
			Type:       ex.Type,
			Prompt:     ex.Prompt,
			Payload:    payload,
			Points:     ex.Points,
		})
	}
	if detail.Exercises == nil {
		detail.Exercises = []model.LessonExercise{}
	}

	writeJSON(w, http.StatusOK, detail)
}

// SubmitAttempt handles POST /api/learning/exercises/{exerciseId}/submit.
// The answer is graded server-side (service.Grade), persisted append-only
// (409 on a duplicate for the same student and exercise), and answered with
// the pinned { correct, explanation, correctAnswer, pointsEarned } result.
func (h *LearningHandler) SubmitAttempt(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireStudent(w, r)
	if !ok {
		return
	}

	exerciseID := r.PathValue("exerciseId")
	exercise, err := h.learningStore.GetExercise(r.Context(), exerciseID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "exercise not found")
			return
		}
		slog.Error("error loading exercise", "error", err, "user_id", user.ID, "exercise_id", exerciseID)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var req model.SubmitRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "malformed request body")
		return
	}
	if len(req.Answer) == 0 {
		writeError(w, http.StatusBadRequest, "answer is required")
		return
	}

	result, err := service.Grade(*exercise, req.Answer)
	if err != nil {
		if errors.Is(err, service.ErrMalformedAnswer) {
			writeError(w, http.StatusBadRequest, "answer does not match the exercise type")
			return
		}
		slog.Error("error grading answer", "error", err, "user_id", user.ID, "exercise_id", exerciseID)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	submission := model.SubmissionRow{
		UserID:       user.ID,
		LessonID:     exercise.LessonID,
		ExerciseID:   exercise.ID,
		AnswerJSON:   string(req.Answer),
		Correct:      result.Correct,
		PointsEarned: result.PointsEarned,
		SubmittedAt:  time.Now().UTC().Format(time.RFC3339),
	}
	if err := h.learningStore.RecordSubmission(r.Context(), submission); err != nil {
		if errors.Is(err, store.ErrDuplicateSubmission) {
			writeError(w, http.StatusConflict, "already submitted for this exercise")
			return
		}
		slog.Error("error recording submission", "error", err, "user_id", user.ID, "exercise_id", exerciseID)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// CompleteLesson handles POST /api/learning/lessons/{lessonId}/complete.
// It is idempotent: re-completing returns the current summary without
// re-awarding XP (FR-008).
func (h *LearningHandler) CompleteLesson(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireStudent(w, r)
	if !ok {
		return
	}

	lessonID := r.PathValue("lessonId")
	summary, err := h.learningStore.CompleteLesson(r.Context(), user.ID, lessonID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "lesson not found")
			return
		}
		slog.Error("error completing lesson", "error", err, "user_id", user.ID, "lesson_id", lessonID)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, summary)
}

// stripAnswerKey returns the student-facing payload for an exercise with its
// answer key and grading data removed (FR-005): no correctOrder, no pronoun
// answers, no targetWord, no correctIndex.
func stripAnswerKey(ex model.ExerciseRow) (json.RawMessage, error) {
	switch ex.Type {
	case model.ExerciseTypeDragDropSentence:
		var p struct {
			Words []string `json:"words"`
			Slots int      `json:"slots"`
		}
		if err := json.Unmarshal([]byte(ex.PayloadJSON), &p); err != nil {
			return nil, err
		}
		return json.Marshal(p)
	case model.ExerciseTypeMatchingPuzzle:
		var p struct {
			Pairs []struct {
				Clue string `json:"clue"`
			} `json:"pairs"`
		}
		if err := json.Unmarshal([]byte(ex.PayloadJSON), &p); err != nil {
			return nil, err
		}
		return json.Marshal(p)
	case model.ExerciseTypeGuessTheWord:
		var p struct {
			Clue      string `json:"clue"`
			HintFirst string `json:"hintFirst"`
			HintTip   string `json:"hintTip"`
		}
		if err := json.Unmarshal([]byte(ex.PayloadJSON), &p); err != nil {
			return nil, err
		}
		return json.Marshal(p)
	case model.ExerciseTypeMultipleChoice:
		var p struct {
			Options []string `json:"options"`
		}
		if err := json.Unmarshal([]byte(ex.PayloadJSON), &p); err != nil {
			return nil, err
		}
		return json.Marshal(p)
	default:
		return nil, errors.New("unknown exercise type " + ex.Type)
	}
}
