package ui

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"renovate-operator/config"
	"renovate-operator/health"

	"github.com/go-logr/logr"
	"github.com/gorilla/mux"
)

func TestRun_RedirectsToBasePathWithTrailingSlash(t *testing.T) {
	t.Setenv("BASE_PATH", "/renovate")
	t.Setenv("SERVER_PORT", "0")
	if err := config.InitializeConfigModule([]config.ConfigItemDescription{
		{Key: "BASE_PATH", Optional: true},
		{Key: "SERVER_PORT", Optional: true},
		{Key: "WEBHOOK_SERVER_UNIFIED_HOST", Optional: true, Default: "false"},
	}); err != nil {
		t.Fatalf("failed to initialize config module: %v", err)
	}
	// Restore the empty base path for the tests that run afterwards.
	t.Cleanup(func() { setBasePath(t, "") })

	s := NewServer(&mockRenovateJobManager{}, nil, nil, logr.Discard(), health.NewHealthCheck(), "test", nil, AccessDefaults{}, SetupEnvironment{})
	s.Run()
	t.Cleanup(func() { _ = s.server.Close() })

	for target, want := range map[string]string{
		"/":             "/renovate/",
		"/renovate":     "/renovate/",
		"/renovate?a=b": "/renovate/?a=b",
	} {
		rec := httptest.NewRecorder()
		s.server.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		if rec.Code != http.StatusFound {
			t.Errorf("GET %s: status = %d, want %d", target, rec.Code, http.StatusFound)
		}
		if got := rec.Header().Get("Location"); got != want {
			t.Errorf("GET %s: Location = %q, want %q", target, got, want)
		}
	}
}

func TestRun_MountsExtraRoutesUnderBasePathAndRoot(t *testing.T) {
	t.Setenv("BASE_PATH", "/renovate")
	t.Setenv("SERVER_PORT", "0")
	if err := config.InitializeConfigModule([]config.ConfigItemDescription{
		{Key: "BASE_PATH", Optional: true},
		{Key: "SERVER_PORT", Optional: true},
		{Key: "WEBHOOK_SERVER_UNIFIED_HOST", Optional: true, Default: "false"},
	}); err != nil {
		t.Fatalf("failed to initialize config module: %v", err)
	}
	t.Cleanup(func() { setBasePath(t, "") })

	s := NewServer(&mockRenovateJobManager{}, nil, nil, logr.Discard(), health.NewHealthCheck(), "test", nil, AccessDefaults{}, SetupEnvironment{})
	s.RegisterRoutes(func(router *mux.Router) {
		router.HandleFunc("/webhook/v1/github", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusAccepted)
		}).Methods("POST")
	})
	s.Run()
	t.Cleanup(func() { _ = s.server.Close() })

	for _, target := range []string{"/renovate/webhook/v1/github", "/webhook/v1/github"} {
		rec := httptest.NewRecorder()
		s.server.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, target, nil))
		if rec.Code != http.StatusAccepted {
			t.Errorf("POST %s: status = %d, want %d", target, rec.Code, http.StatusAccepted)
		}
	}
}
