package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"renovate-operator/config"
	"testing"
	"time"

	"github.com/go-logr/logr"
)

func testEncryptionKey(t *testing.T) [32]byte {
	t.Helper()
	key, err := ComputeEncryptionKey("test-secret-key-with-32-chars!!!")
	if err != nil {
		t.Fatalf("ComputeEncryptionKey failed: %v", err)
	}
	return key
}

func TestGetSession_ValidWithGroups(t *testing.T) {
	base, err := newBaseAuth(testEncryptionKey(t), logr.Discard(), NewMemorySessionStore())
	if err != nil {
		t.Fatalf("Failed to create baseAuth: %v", err)
	}
	auth := &base

	// Create a session with groups
	sessionData := sessionData{
		Version: currentSessionVersion,
		Email:   "test@example.com",
		Name:    "Test User",
		Groups:  []string{"team-a"},
		Expiry:  time.Now().Add(1 * time.Hour).Unix(),
	}

	ctx := context.Background()
	encrypted, err := auth.encryptSession(ctx, sessionData)
	if err != nil {
		t.Fatalf("Failed to encrypt session: %v", err)
	}

	// Create request with session cookie
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: encrypted,
	})

	session, err := auth.getSession(req)
	if err != nil {
		t.Fatalf("getSession failed: %v", err)
	}

	if session.Email != "test@example.com" {
		t.Errorf("Expected email test@example.com, got %s", session.Email)
	}
	if len(session.Groups) != 1 || session.Groups[0] != "team-a" {
		t.Errorf("Groups not retrieved correctly: %v", session.Groups)
	}
}

// TestGetSession_RejectsStaleLayout covers the upgrade path: a session minted by
// an operator that predates Username and EmailVerified carries neither, so
// resolving access against it would silently grant nothing for the rest of its
// 24h lifetime. It has to be rejected so the user is sent back through login.
func TestGetSession_RejectsStaleLayout(t *testing.T) {
	base, err := newBaseAuth(testEncryptionKey(t), logr.Discard(), NewMemorySessionStore())
	if err != nil {
		t.Fatalf("Failed to create baseAuth: %v", err)
	}
	auth := &base

	stale := sessionData{
		// No Version: what an older operator wrote.
		Email:  "test@example.com",
		Name:   "Test User",
		Expiry: time.Now().Add(1 * time.Hour).Unix(),
	}

	ctx := context.Background()
	encrypted, err := auth.encryptSession(ctx, stale)
	if err != nil {
		t.Fatalf("Failed to encrypt session: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: encrypted})

	if _, err := auth.getSession(req); err == nil {
		t.Fatal("getSession accepted a session with a stale layout, expected it to force re-authentication")
	}
}

func TestEncryptDecryptSession_PreservesGroups(t *testing.T) {
	base, err := newBaseAuth(testEncryptionKey(t), logr.Discard(), NewMemorySessionStore())
	if err != nil {
		t.Fatalf("Failed to create baseAuth: %v", err)
	}
	auth := &base

	originalSession := sessionData{
		Version: currentSessionVersion,
		Email:   "test@example.com",
		Name:    "Test User",
		Groups:  []string{"team-a", "team-b", "team-c"},
		Expiry:  time.Now().Add(1 * time.Hour).Unix(),
	}

	ctx := context.Background()
	encrypted, err := auth.encryptSession(ctx, originalSession)
	if err != nil {
		t.Fatalf("Failed to encrypt session: %v", err)
	}

	decrypted, err := auth.decryptSession(ctx, encrypted)
	if err != nil {
		t.Fatalf("Failed to decrypt session: %v", err)
	}

	if len(decrypted.Groups) != len(originalSession.Groups) {
		t.Errorf("Groups length mismatch: expected %d, got %d", len(originalSession.Groups), len(decrypted.Groups))
	}

	for i, group := range originalSession.Groups {
		if decrypted.Groups[i] != group {
			t.Errorf("Group %d mismatch: expected %s, got %s", i, group, decrypted.Groups[i])
		}
	}
}

// TestCookieDeletionFlags verifies proper flags on cookie deletion
func TestCookieDeletionFlags(t *testing.T) {
	auth := &baseAuth{
		logger:       logr.Discard(),
		sessionStore: NewMemorySessionStore(),
	}

	w := httptest.NewRecorder()
	auth.clearSessionCookie(w)

	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("Expected 1 cookie, got %d", len(cookies))
	}

	cookie := cookies[0]
	if cookie.Name != sessionCookieName {
		t.Errorf("Expected cookie name %s, got %s", sessionCookieName, cookie.Name)
	}
	if cookie.MaxAge != -1 {
		t.Errorf("Expected MaxAge -1, got %d", cookie.MaxAge)
	}
	if !cookie.HttpOnly {
		t.Error("Expected HttpOnly to be true")
	}
}

func TestGetSessionFromContext_WithSession(t *testing.T) {
	session := &sessionData{
		Version: currentSessionVersion,
		Email:   "test@example.com",
		Name:    "Test User",
		Groups:  []string{"team-a"},
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	ctx := context.WithValue(req.Context(), sessionContextKey, session)
	req = req.WithContext(ctx)

	retrievedSession := getSessionFromContext(req)
	if retrievedSession == nil {
		t.Fatal("Expected session, got nil")
	}

	if retrievedSession.Email != "test@example.com" {
		t.Errorf("Expected email test@example.com, got %s", retrievedSession.Email)
	}
	if len(retrievedSession.Groups) != 1 || retrievedSession.Groups[0] != "team-a" {
		t.Errorf("Groups not retrieved correctly: %v", retrievedSession.Groups)
	}
}

func TestGetSessionFromContext_NoSession(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	retrievedSession := getSessionFromContext(req)
	if retrievedSession != nil {
		t.Errorf("Expected nil session, got %+v", retrievedSession)
	}
}

func TestAuthMiddleware_StoresSessionInContext(t *testing.T) {
	defs := []config.ConfigItemDescription{
		{Key: "WEBHOOK_SERVER_UNIFIED_HOST", Optional: true, Default: "false"},
	}

	if err := config.InitializeConfigModule(defs); err != nil {
		t.Fatalf("failed to initialize config module: %v", err)
	}

	base, err := newBaseAuth(testEncryptionKey(t), logr.Discard(), NewMemorySessionStore())
	if err != nil {
		t.Fatalf("Failed to create baseAuth: %v", err)
	}
	auth := &base

	// Create a valid session cookie
	session := sessionData{
		Version: currentSessionVersion,
		Email:   "test@example.com",
		Name:    "Test User",
		Groups:  []string{"team-a"},
		Expiry:  time.Now().Add(1 * time.Hour).Unix(),
	}

	ctx := context.Background()
	encrypted, err := auth.encryptSession(ctx, session)
	if err != nil {
		t.Fatalf("Failed to encrypt session: %v", err)
	}

	// Create a handler that checks if session is in context
	var capturedSession *sessionData
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedSession = getSessionFromContext(r)
		w.WriteHeader(http.StatusOK)
	})

	// Wrap with auth middleware
	middleware := auth.authMiddleware(testHandler)

	// Create request with session cookie
	req := httptest.NewRequest(http.MethodGet, "/api/test", nil)
	req.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: encrypted,
	})

	w := httptest.NewRecorder()
	middleware.ServeHTTP(w, req)

	if capturedSession == nil {
		t.Fatal("Session was not stored in context")
	}

	if capturedSession.Email != "test@example.com" {
		t.Errorf("Expected email test@example.com, got %s", capturedSession.Email)
	}
	if len(capturedSession.Groups) != 1 || capturedSession.Groups[0] != "team-a" {
		t.Errorf("Groups not in context correctly: %v", capturedSession.Groups)
	}
}

func TestAuthMiddleware_SessionlessRequests(t *testing.T) {
	defs := []config.ConfigItemDescription{
		{Key: "WEBHOOK_SERVER_UNIFIED_HOST", Optional: true, Default: "false"},
	}

	if err := config.InitializeConfigModule(defs); err != nil {
		t.Fatalf("failed to initialize config module: %v", err)
	}

	base, err := newBaseAuth(testEncryptionKey(t), logr.Discard(), NewMemorySessionStore())
	if err != nil {
		t.Fatalf("Failed to create baseAuth: %v", err)
	}
	auth := &base

	tests := []struct {
		name         string
		path         string
		wantHandler  bool
		wantStatus   int
		wantLocation string
	}{
		{
			name:        "anonymous-capable read route reaches the handler",
			path:        "/api/v1/renovatejobs",
			wantHandler: true,
			wantStatus:  http.StatusOK,
		},
		{
			name:        "dashboard reaches the handler",
			path:        "/",
			wantHandler: true,
			wantStatus:  http.StatusOK,
		},
		{
			name:       "mutating route is rejected",
			path:       "/api/v1/renovate",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:         "unlisted page redirects to login",
			path:         "/some-page",
			wantStatus:   http.StatusFound,
			wantLocation: "/auth/login",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reached := false
			middleware := auth.authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reached = true
				if getSessionFromContext(r) != nil {
					t.Error("expected no session in context for a sessionless request")
				}
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()
			middleware.ServeHTTP(w, req)

			if reached != tt.wantHandler {
				t.Errorf("handler reached = %v, want %v", reached, tt.wantHandler)
			}
			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantLocation != "" && w.Header().Get("Location") != tt.wantLocation {
				t.Errorf("Location = %q, want %q", w.Header().Get("Location"), tt.wantLocation)
			}
		})
	}
}

func TestIsPublicPath(t *testing.T) {
	defs := []config.ConfigItemDescription{
		{Key: "WEBHOOK_SERVER_UNIFIED_HOST", Optional: true, Default: "false"},
	}

	if err := config.InitializeConfigModule(defs); err != nil {
		t.Fatalf("failed to initialize config module: %v", err)
	}

	public := []string{
		"/health",
		"/api/v1/auth/status",
		// Has to reach a visitor who cannot sign in yet, since an unenforceable
		// rule set hides every job from everyone.
		"/api/v1/access/status",
		"/auth/login",
		"/auth/callback",
		"/js/babel.min.js",
		"/css/styles.css",
		"/assets/favicon.png",
		"/components/StatBadge.js",
		"/favicon.ico",
	}
	for _, path := range public {
		if !isPublicPath(path) {
			t.Errorf("expected %s to be public", path)
		}
	}

	protected := []string{
		"/",
		"/api/v1/renovatejobs",
		"/pages/logs.html",
	}
	for _, path := range protected {
		if isPublicPath(path) {
			t.Errorf("expected %s to be protected", path)
		}
	}
}

func TestSessionDuration_DefaultAndConfigured(t *testing.T) {
	for name, tc := range map[string]struct {
		ttl  time.Duration
		want time.Duration
	}{
		"unset uses 24h default": {0, 24 * time.Hour},
		"configured 7 days":      {7 * 24 * time.Hour, 7 * 24 * time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			base, err := newBaseAuth(testEncryptionKey(t), logr.Discard(), NewMemorySessionStore())
			if err != nil {
				t.Fatalf("newBaseAuth: %v", err)
			}
			base.sessionTTL = tc.ttl

			before := time.Now()
			completeURL, err := base.buildCompleteURL(context.Background(), "user@example.com", "User")
			if err != nil {
				t.Fatalf("buildCompleteURL: %v", err)
			}
			w := httptest.NewRecorder()
			base.handleComplete(w, httptest.NewRequest(http.MethodGet, completeURL, nil))

			c := sessionCookie(w)
			if c == nil {
				t.Fatal("no session cookie set")
			}
			if got := time.Duration(c.MaxAge) * time.Second; got != tc.want {
				t.Errorf("cookie MaxAge = %v, want %v", got, tc.want)
			}

			session, err := base.decryptSession(context.Background(), c.Value)
			if err != nil {
				t.Fatalf("decryptSession: %v", err)
			}
			gotExpiry := time.Unix(session.Expiry, 0)
			if gotExpiry.Before(before.Add(tc.want).Add(-time.Second)) || gotExpiry.After(time.Now().Add(tc.want).Add(time.Second)) {
				t.Errorf("session expiry = %v, want about now+%v", gotExpiry, tc.want)
			}
		})
	}
}

func TestAuthMiddleware_UnifiedWebhooksUnderBasePathArePublic(t *testing.T) {
	t.Setenv("BASE_PATH", "/renovate")
	t.Setenv("WEBHOOK_SERVER_UNIFIED_HOST", "true")
	if err := config.InitializeConfigModule([]config.ConfigItemDescription{
		{Key: "BASE_PATH", Optional: true},
		{Key: "WEBHOOK_SERVER_UNIFIED_HOST", Optional: true, Default: "false"},
	}); err != nil {
		t.Fatalf("failed to initialize config module: %v", err)
	}
	t.Cleanup(func() { setBasePath(t, "") })

	base, err := newBaseAuth(testEncryptionKey(t), logr.Discard(), NewMemorySessionStore())
	if err != nil {
		t.Fatalf("Failed to create baseAuth: %v", err)
	}

	for _, path := range []string{"/renovate/webhook/v1/github", "/webhook/v1/github"} {
		reached := false
		middleware := base.authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reached = true
			w.WriteHeader(http.StatusOK)
		}))
		w := httptest.NewRecorder()
		middleware.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, nil))
		if !reached || w.Code != http.StatusOK {
			t.Errorf("POST %s: reached = %v, status = %d; want handler reached with 200", path, reached, w.Code)
		}
	}
}
