package ui

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math/big"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"renovate-operator/config"
	"renovate-operator/health"

	"github.com/go-logr/logr"
)

// newSigningOIDCProvider serves a provider that signs every visitor in without a
// prompt, the way an identity provider with an active SSO session does.
func newSigningOIDCProvider(t *testing.T, clientID string) *httptest.Server {
	t.Helper()
	signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	encodeSegment := base64.RawURLEncoding.EncodeToString

	mux := http.NewServeMux()
	provider := httptest.NewServer(mux)
	t.Cleanup(provider.Close)

	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                provider.URL,
			"authorization_endpoint":                provider.URL + "/authorize",
			"token_endpoint":                        provider.URL + "/token",
			"jwks_uri":                              provider.URL + "/keys",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "test",
			"n": encodeSegment(signingKey.N.Bytes()),
			"e": encodeSegment(big.NewInt(int64(signingKey.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		callback := r.URL.Query().Get("redirect_uri") + "?" + url.Values{
			"code":  {"code"},
			"state": {r.URL.Query().Get("state")},
		}.Encode()
		http.Redirect(w, r, callback, http.StatusFound)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, _ *http.Request) {
		header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "test"})
		claims, _ := json.Marshal(map[string]any{
			"iss": provider.URL, "aud": clientID, "sub": "user", "email": "user@example.com", "name": "User",
			"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
		})
		signingInput := encodeSegment(header) + "." + encodeSegment(claims)
		digest := sha256.Sum256([]byte(signingInput))
		signature, err := rsa.SignPKCS1v15(rand.Reader, signingKey, crypto.SHA256, digest[:])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "at", "token_type": "Bearer",
			"id_token": signingInput + "." + encodeSegment(signature),
		})
	})
	return provider
}

// startOperatorBehindOIDC serves the complete UI server with OIDC enabled and
// returns the URL it is reachable at, without the base path.
func startOperatorBehindOIDC(t *testing.T, basePath string, manager *mockRenovateJobManager) string {
	t.Helper()
	t.Setenv("BASE_PATH", basePath)
	t.Setenv("SERVER_PORT", "0")
	if err := config.InitializeConfigModule([]config.ConfigItemDescription{
		{Key: "BASE_PATH", Optional: true},
		{Key: "SERVER_PORT", Optional: true},
		{Key: "WEBHOOK_SERVER_UNIFIED_HOST", Optional: true, Default: "false"},
	}); err != nil {
		t.Fatalf("failed to initialize config module: %v", err)
	}
	t.Cleanup(func() { setBasePath(t, "") })

	// The callback URL has to be known before the handler can be built.
	var handler http.Handler
	operator := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(operator.Close)

	const clientID = "renovate-operator"
	auth, err := NewOIDCAuth(context.Background(), OIDCConfig{
		IssuerURL:   newSigningOIDCProvider(t, clientID).URL,
		ClientID:    clientID,
		RedirectURL: operator.URL + withBase("/auth/callback"),
		PKCEEnabled: true,
	}, testEncryptionKey(t), logr.Discard(), NewMemorySessionStore())
	if err != nil {
		t.Fatalf("NewOIDCAuth: %v", err)
	}

	server := NewServer(manager, &mockDiscoveryAgent{}, &mockScheduler{}, logr.Discard(), health.NewHealthCheck(), "test",
		auth, AccessDefaults{AuthorizationDisabled: true}, SetupEnvironment{})
	server.Run()
	t.Cleanup(func() { _ = server.server.Close() })
	handler = server.server.Handler
	return operator.URL
}

var metaRefreshTarget = regexp.MustCompile(`content="0;url=([^"]*)"`)

// signInFrom walks the whole login the way a browser does, starting at loginURL,
// and returns the page the visitor is finally sent to.
func signInFrom(t *testing.T, browser *http.Client, loginURL string) string {
	t.Helper()
	response, err := browser.Get(loginURL)
	if err != nil {
		t.Fatalf("GET %s: %v", loginURL, err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("failed to read response: %v", err)
	}
	match := metaRefreshTarget.FindSubmatch(body)
	if response.StatusCode != http.StatusOK || match == nil {
		t.Fatalf("login did not complete: status = %d, body = %q", response.StatusCode, body)
	}
	return html.UnescapeString(string(match[1]))
}

func newBrowser(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar.New: %v", err)
	}
	return &http.Client{Jar: jar}
}

func TestLogin_ReturnsToTheRequestedPage(t *testing.T) {
	for _, basePath := range []string{"", "/renovate"} {
		t.Run(fmt.Sprintf("base path %q", basePath), func(t *testing.T) {
			operatorURL := startOperatorBehindOIDC(t, basePath, &mockRenovateJobManager{})
			for _, page := range []string{
				"/?filter=failed&search=team%20pay%26x",
				"/logs?namespace=default&renovate=team-payments&project=acme%2Fledger",
				`/?search=%22%3E%3Cscript%3E`,
			} {
				want := basePath + page
				loginURL := operatorURL + basePath + "/auth/login?return_to=" + url.QueryEscape(want)
				if got := signInFrom(t, newBrowser(t), loginURL); got != want {
					t.Errorf("signed in from %q, landed on %q", want, got)
				}
			}
		})
	}
}

func TestLogin_ProtectedPageReturnsAfterLogin(t *testing.T) {
	operatorURL := startOperatorBehindOIDC(t, "/renovate", &mockRenovateJobManager{})
	if got := signInFrom(t, newBrowser(t), operatorURL+"/renovate/setup?step=2"); got != "/renovate/setup?step=2" {
		t.Errorf("landed on %q, want the page that required the login", got)
	}
}

func TestLogin_AbandonedLoginDoesNotLeakItsReturnPage(t *testing.T) {
	operatorURL := startOperatorBehindOIDC(t, "", &mockRenovateJobManager{})
	browser := newBrowser(t)

	// Stops at the redirect to the provider, like a visitor closing the tab.
	browser.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	response, err := browser.Get(operatorURL + "/auth/login?return_to=" + url.QueryEscape("/?filter=failed"))
	if err != nil {
		t.Fatalf("abandoned login: %v", err)
	}
	_ = response.Body.Close()

	browser.CheckRedirect = nil
	if got := signInFrom(t, browser, operatorURL+"/auth/login"); got != "/" {
		t.Errorf("landed on %q, want /", got)
	}
}

func TestSanitizeReturnPage(t *testing.T) {
	setBasePath(t, "/renovate")
	t.Cleanup(func() { setBasePath(t, "") })

	for target, want := range map[string]string{
		"/renovate/?filter=failed":       "/renovate/?filter=failed",
		"/renovate/logs?project=a%2Fb":   "/renovate/logs?project=a%2Fb",
		"":                               "",
		"/":                              "",
		"/logs":                          "",
		"/renovate-other/logs":           "",
		"/other-app/":                    "",
		"https://evil.example/renovate/": "",
		"//evil.example/renovate/":       "",
		`/\evil.example/renovate/`:       "",
		"javascript:alert(1)":            "",
		"/renovate//evil.example":        "",
		"/renovate/../other-app":         "",
		"/renovate/auth/logout":          "",
		"/renovate/logs/../auth/logout":  "",
		"/renovate/api/v1/renovatejobs":  "",
		"/renovate/\r\nSet-Cookie: a=b":  "",
		"/renovate/?search=" + strings.Repeat("a", maxReturnPageLength): "",
	} {
		if got := sanitizeReturnPage(target); got != want {
			t.Errorf("sanitizeReturnPage(%q) = %q, want %q", target, got, want)
		}
	}
}

func TestGitHubLogin_RemembersTheReturnPage(t *testing.T) {
	provider, _ := newTestGitHubOAuth(t, http.NotFoundHandler())
	response := httptest.NewRecorder()
	provider.HandleLogin(response, httptest.NewRequest(http.MethodGet, "/auth/login?return_to=%2F%3Ffilter%3Dfailed", nil))

	callback := httptest.NewRequest(http.MethodGet, "/auth/complete", nil)
	for _, cookie := range response.Result().Cookies() {
		callback.AddCookie(cookie)
	}
	if got := rememberedReturnPage(callback); got != "/?filter=failed" {
		t.Errorf("remembered page = %q, want /?filter=failed", got)
	}
}
