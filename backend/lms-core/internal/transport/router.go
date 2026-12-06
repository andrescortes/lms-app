package transport

import (
	"log/slog"
	"net/http"
)

func NewRouter(healthHandler *HealthHandler, levelHandler *LevelHandler, learningHandler *LearningHandler) http.Handler {
	mux := http.NewServeMux()

	// monitoring intern
	mux.HandleFunc("GET /health", healthHandler.Check)

	// Endpoints protect pedagogy by headers from gateway
	mux.Handle("GET /api/lms/levels", TrustedGatewayMiddleware(http.HandlerFunc(levelHandler.GetLevels)))

	// CEFR A1 learning module (pinned paths, contracts/api.md). Identity comes
	// from the gateway's trusted X-User-* headers only (FR-009).
	mux.Handle("GET /api/learning/units", TrustedGatewayMiddleware(http.HandlerFunc(learningHandler.ListUnits)))
	mux.Handle("GET /api/learning/lessons/{lessonId}", TrustedGatewayMiddleware(http.HandlerFunc(learningHandler.GetLesson)))
	mux.Handle("POST /api/learning/exercises/{exerciseId}/submit", TrustedGatewayMiddleware(http.HandlerFunc(learningHandler.SubmitAttempt)))
	mux.Handle("POST /api/learning/lessons/{lessonId}/complete", TrustedGatewayMiddleware(http.HandlerFunc(learningHandler.CompleteLesson)))

	return recoveryMiddleware(mux)
}

func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				slog.Error("panic recovered in HTTP request",
					"error", err,
					"method", r.Method,
					"path", r.URL.Path,
				)
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
