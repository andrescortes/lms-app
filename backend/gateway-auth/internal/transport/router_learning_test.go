package transport

// FR-009 coverage: the learning endpoints must sit behind the gateway's
// authentication boundary. These tests exercise the REAL gateway router
// (NewRouter) for the /api/learning/ proxy route added in this diff:
// unauthenticated requests are rejected with 401 and never reach the
// upstream, while authenticated requests are proxied with the path intact
// and the verified claims available to the proxy handler.

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"lms-app/backend/gateway-auth/internal/model"
	"lms-app/backend/gateway-auth/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRouter_LearningRoutes_RequireAuth(t *testing.T) {
	jwtService := service.NewJWTService("test-secret-key", 15*time.Minute)

	proxyReached := false
	proxiedPath := ""
	proxiedUser := ""
	lmsProxy := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyReached = true
		proxiedPath = r.URL.Path
		if claims, ok := GetUserClaims(r.Context()); ok {
			proxiedUser = claims.Subject
		}
		w.WriteHeader(http.StatusOK)
	})

	router := NewRouter(nil, nil, jwtService, lmsProxy)

	learningRequests := []struct {
		method string
		path   string // with query, for the request line
		route  string // path only, for the upstream assertion
	}{
		{http.MethodGet, "/api/learning/units?level=A1", "/api/learning/units"},
		{http.MethodGet, "/api/learning/lessons/a1-u1-l1", "/api/learning/lessons/a1-u1-l1"},
		{http.MethodPost, "/api/learning/exercises/a1-u1-l1-e1/submit", "/api/learning/exercises/a1-u1-l1-e1/submit"},
		{http.MethodPost, "/api/learning/lessons/a1-u1-l1/complete", "/api/learning/lessons/a1-u1-l1/complete"},
	}

	t.Run("unauthenticated requests are rejected and never proxied", func(t *testing.T) {
		for _, tc := range learningRequests {
			proxyReached = false
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)

			assert.Equal(t, http.StatusUnauthorized, rr.Code, "%s %s without token", tc.method, tc.path)
			assert.False(t, proxyReached, "%s %s reached the upstream without auth", tc.method, tc.path)
		}
	})

	t.Run("authenticated requests are proxied with the path intact", func(t *testing.T) {
		token, err := jwtService.GenerateAccessToken(&model.User{
			ID:        "student-1",
			Email:     "student@example.com",
			Role:      "student",
			CEFRLevel: "A1",
		})
		require.NoError(t, err)

		for _, tc := range learningRequests {
			proxyReached = false
			proxiedPath = ""
			proxiedUser = ""
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)

			assert.Equal(t, http.StatusOK, rr.Code, "%s %s with token", tc.method, tc.path)
			assert.True(t, proxyReached, "%s %s did not reach the upstream", tc.method, tc.path)
			// No path rewriting: the pinned learning paths arrive as-is.
			assert.Equal(t, tc.route, proxiedPath, "proxied path for %s", tc.path)
			assert.Equal(t, "student-1", proxiedUser, "verified identity not available to proxy")
		}
	})

	t.Run("garbage token is rejected", func(t *testing.T) {
		proxyReached = false
		req := httptest.NewRequest(http.MethodGet, "/api/learning/units?level=A1", nil)
		req.Header.Set("Authorization", "Bearer not-a-jwt")
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
		assert.False(t, proxyReached)
	})
}
