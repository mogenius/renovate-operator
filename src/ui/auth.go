package ui

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"renovate-operator/config"
	"strings"
	"time"

	"github.com/go-logr/logr"
)

const (
	sessionCookieName   = "renovate_session"
	stateCookieName     = "oauth_state"
	authCompletedCookie = "auth_completed"
	// defaultSessionDuration is how long a session stays valid when no explicit
	// duration is configured (SESSION_DURATION).
	defaultSessionDuration = 24 * time.Hour
	// maxCookieSize is the per-cookie limit browsers enforce on name plus
	// value; larger cookies are silently discarded.
	maxCookieSize = 4096
)

// currentSessionVersion is bumped whenever a field access control reads is added
// to sessionData. Sessions minted by an older operator are then discarded.
const currentSessionVersion = 1

type contextKey string

const sessionContextKey contextKey = "session"

type sessionData struct {
	Version       int      `json:"v,omitempty"`
	Email         string   `json:"email"`
	Name          string   `json:"name"`
	EmailVerified bool     `json:"ev,omitempty"`
	Username      string   `json:"username,omitempty"`
	Expiry        int64    `json:"exp"`
	AccessToken   string   `json:"at,omitempty"`
	Groups        []string `json:"groups"`
	// IDToken holds the raw OIDC ID token for RP-initiated logout (id_token_hint).
	IDToken string `json:"idt,omitempty"`
}

// identities returns the values user-based access rules may match, normalized
// the same way the configured rules are.
func (s *sessionData) identities() []string {
	if s == nil {
		return nil
	}
	ids := make([]string, 0, 2)
	candidates := []string{s.Username}
	if s.EmailVerified {
		candidates = append(candidates, s.Email)
	}
	for _, id := range candidates {
		if id = strings.ToLower(strings.TrimSpace(id)); id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// getSessionFromContext retrieves the session from the request context.
func getSessionFromContext(r *http.Request) *sessionData {
	session, ok := r.Context().Value(sessionContextKey).(*sessionData)
	if !ok {
		return nil
	}
	return session
}

// AuthProvider is the interface that both OIDC and GitHub OAuth implement.
type AuthProvider interface {
	HandleLogin(w http.ResponseWriter, r *http.Request)
	HandleCallback(w http.ResponseWriter, r *http.Request)
	HandleComplete(w http.ResponseWriter, r *http.Request)
	HandleLogout(w http.ResponseWriter, r *http.Request)
	HandleAuthStatus(w http.ResponseWriter, r *http.Request)
	AuthMiddleware(next http.Handler) http.Handler
	SupportsGroups() bool
}

// baseAuth contains shared session and middleware logic for all auth providers.
type baseAuth struct {
	gcm          cipher.AEAD
	logger       logr.Logger
	sessionStore SessionStore
	// sessionTTL is the session lifetime; zero means defaultSessionDuration.
	sessionTTL time.Duration
}

// sessionDuration returns the configured session lifetime.
func (b *baseAuth) sessionDuration() time.Duration {
	if b.sessionTTL > 0 {
		return b.sessionTTL
	}
	return defaultSessionDuration
}

// ComputeEncryptionKey derives a 32-byte AES key from a session secret.
// If secret is empty, a cryptographically random key is generated.
func ComputeEncryptionKey(secret string) ([32]byte, error) {
	var key [32]byte
	if secret != "" {
		key = sha256.Sum256([]byte(secret))
	} else {
		if _, err := io.ReadFull(rand.Reader, key[:]); err != nil {
			return key, fmt.Errorf("failed to generate encryption key: %w", err)
		}
	}
	return key, nil
}

// DeriveSubKeys derives two independent 32-byte keys from a master key
// using SHA-256 with domain separation. This ensures the cookie encryption
// key and the session store at-rest encryption key are cryptographically
// independent, so a compromise of one does not affect the other.
func DeriveSubKeys(masterKey [32]byte) (cookieKey, storeKey [32]byte) {
	cookieKey = sha256.Sum256(append(masterKey[:], []byte("cookie-encryption")...))
	storeKey = sha256.Sum256(append(masterKey[:], []byte("store-encryption")...))
	return
}

// newBaseAuth initialises the shared auth fields using a pre-computed
// 32-byte AES key. The caller is responsible for deriving the key via
// ComputeEncryptionKey and DeriveSubKeys so that keys are computed
// exactly once and are domain-separated.
func newBaseAuth(key [32]byte, logger logr.Logger, store SessionStore) (baseAuth, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return baseAuth{}, err
	}

	return baseAuth{
		gcm:          gcm,
		logger:       logger,
		sessionStore: store,
	}, nil
}

// newGCM creates an AES-GCM cipher from the given 32-byte key.
func newGCM(key [32]byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, fmt.Errorf("failed to create AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}
	return gcm, nil
}

// sealGCM encrypts plaintext using AES-GCM and returns nonce||ciphertext.
func sealGCM(gcm cipher.AEAD, plaintext []byte) ([]byte, error) {
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// openGCM decrypts nonce||ciphertext produced by sealGCM.
func openGCM(gcm cipher.AEAD, data []byte) ([]byte, error) {
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

func isPublicPath(path string) bool {
	// Health, auth endpoints, auth status API.
	// The access status carries no job data and has to reach a visitor who
	// cannot sign in yet, since an unenforceable rule set hides everything.
	if path == "/health" || path == "/api/v1/auth/status" || path == "/api/v1/access/status" {
		return true
	}
	if strings.HasPrefix(path, "/auth/") {
		return true
	}
	// Static assets must be accessible without auth so the page can render.
	// /components/ is fetched via XHR (Babel), which cannot follow the
	// cross-origin redirect to the identity provider — a 302 there breaks
	// rendering entirely instead of triggering a login.
	if strings.HasPrefix(path, "/js/") || strings.HasPrefix(path, "/css/") ||
		strings.HasPrefix(path, "/assets/") || strings.HasPrefix(path, "/components/") ||
		path == "/favicon.ico" {
		return true
	}

	if config.GetValue("WEBHOOK_SERVER_UNIFIED_HOST") == "true" && strings.HasPrefix(path, "/webhook") {
		return true
	}

	return false
}

func isAnonymousReadPath(path string) bool {
	switch path {
	case "/", "/index.html", "/logs",
		"/api/v1/version",
		"/api/v1/renovatejobs",
		"/api/v1/logs",
		"/api/v1/discovery/status":
		return true
	}
	return false
}

func (b *baseAuth) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Strip the configured base path so route matching below operates on
		// application-relative paths regardless of the sub-path the UI is
		// served under.
		base := BasePath()
		// When BASE_PATH is set, cookies are scoped to that path, so the root "/"
		// must remain accessible to allow the redirect to the base path.
		if base != "" && r.URL.Path == "/" {
			next.ServeHTTP(w, r)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, base)
		if path == "" {
			path = "/"
		}

		// Allow public paths without authentication
		if isPublicPath(path) {
			next.ServeHTTP(w, r)
			return
		}

		// Check session
		session, err := b.getSession(r)
		if err != nil || session == nil {
			if err != nil {
				b.logger.Info("session check failed", "path", path, "error", err.Error())
			}

			// Detect auth redirect loop: if the auth_completed marker cookie is
			// present, the OAuth callback just succeeded but the session cookie
			// cannot be read. This typically means the encryption key differs
			// between replicas (SESSION_SECRET not set).
			if _, markerErr := r.Cookie(authCompletedCookie); markerErr == nil {
				http.SetCookie(w, &http.Cookie{Name: authCompletedCookie, Value: "", Path: cookiePath(), MaxAge: -1, HttpOnly: true})
				w.Header().Set("Content-Type", "text/plain")
				w.WriteHeader(http.StatusInternalServerError)
				_, err := fmt.Fprintf(w, "Authentication loop detected: login succeeded but the session cookie "+
					"could not be verified. This usually means GITHUB_SESSION_SECRET or OIDC_SESSION_SECRET "+
					"is not set, or differs between replicas. It can also occur when the session store "+
					"is unavailable (pod restart with in-memory store, or Valkey connectivity issue).")
				if err != nil {
					b.logger.Error(err, "failed to write error response")
				}
				return
			}

			if isAnonymousReadPath(path) {
				next.ServeHTTP(w, r)
				return
			}

			// Audit log failed authentication attempt
			b.logger.V(1).Info("Unauthenticated request rejected",
				"path", path,
				"method", r.Method,
				"remote_addr", r.RemoteAddr,
				"user_agent", r.UserAgent())

			// API requests get 401
			if strings.HasPrefix(path, "/api/") {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
				return
			}
			// UI requests get redirected to login
			b.logger.Info("redirecting to login", "path", path)
			http.Redirect(w, r, loginURLReturningTo(r), http.StatusFound)
			return
		}

		// Clean up marker cookie after successful session read
		if _, markerErr := r.Cookie(authCompletedCookie); markerErr == nil {
			http.SetCookie(w, &http.Cookie{Name: authCompletedCookie, Value: "", Path: cookiePath(), MaxAge: -1, HttpOnly: true})
		}

		// Add session to context
		ctx := context.WithValue(r.Context(), sessionContextKey, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (b *baseAuth) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	session, _ := b.getSession(r)

	result := map[string]any{
		"enabled": true,
	}

	if session != nil {
		result["authenticated"] = true
		result["email"] = session.Email
		result["name"] = session.Name
	} else {
		result["authenticated"] = false
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func isHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return r.Header.Get("X-Forwarded-Proto") == "https"
}

// buildCompleteURL encrypts the session data and returns a redirect URL to
// /auth/complete. This separates the OAuth callback (which some proxies
// interfere with) from the cookie-setting step.
func (b *baseAuth) buildCompleteURL(ctx context.Context, email, name string, opts ...func(*sessionData)) (string, error) {
	session := sessionData{
		Version: currentSessionVersion,
		Email:   email,
		Name:    name,
		Groups:  []string{},
		Expiry:  time.Now().Add(b.sessionDuration()).Unix(),
	}
	for _, opt := range opts {
		opt(&session)
	}

	encrypted, err := b.encryptSession(ctx, session)
	if err != nil {
		return "", err
	}

	return withBase("/auth/complete") + "?s=" + url.QueryEscape(encrypted), nil
}

// handleComplete reads the encrypted session token from the URL query parameter,
// validates it, sets the session cookie, and redirects to the page the login was
// started from.
// This handler is called on a separate first-party request (not the OAuth
// callback), so reverse proxies won't strip the Set-Cookie header.
func (b *baseAuth) handleComplete(w http.ResponseWriter, r *http.Request) {
	sessionValue := r.URL.Query().Get("s")
	if sessionValue == "" {
		http.Error(w, "missing session parameter", http.StatusBadRequest)
		return
	}

	var freshCookie string
	var logEmail string

	if b.sessionStore == nil {
		// Cookie-only mode: the URL param contains encrypted session data.
		// Decrypt to validate, then re-encrypt for the cookie (different
		// nonce, so the URL token cannot be replayed as a cookie value).
		session, err := b.decryptSessionData(sessionValue)
		if err != nil {
			b.logger.Error(err, "failed to decrypt session token in /auth/complete")
			http.Error(w, "invalid session token", http.StatusBadRequest)
			return
		}
		freshCookie, err = b.encryptSessionData(*session)
		if err != nil {
			b.logger.Error(err, "failed to re-encrypt session for cookie")
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if size := len(sessionCookieName) + len(freshCookie); size > maxCookieSize {
			b.logger.Error(nil, "session exceeds the browser cookie size limit; configure the memory or Valkey session store",
				"groups", len(session.Groups), "cookieSize", size, "limit", maxCookieSize)
			http.Error(w, "session too large for cookie storage, the operator requires a server-side session store", http.StatusInternalServerError)
			return
		}
		logEmail = session.Email
	} else {
		// Server-side mode: decrypt the session ID, rotate it, save under new ID.
		sessionID, err := b.decryptString(sessionValue)
		if err != nil {
			b.logger.Error(err, "failed to decrypt session token in /auth/complete")
			http.Error(w, "invalid session token", http.StatusBadRequest)
			return
		}

		session, err := b.sessionStore.Load(r.Context(), sessionID)
		if err != nil {
			b.logger.Error(err, "session not found in store during /auth/complete")
			http.Error(w, "invalid session token", http.StatusBadRequest)
			return
		}

		newSessionID, err := generateRandomString(32)
		if err != nil {
			b.logger.Error(err, "failed to generate new session ID")
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		ttl := time.Duration(session.Expiry-time.Now().Unix()) * time.Second
		if ttl <= 0 {
			ttl = b.sessionDuration()
		}
		if err := b.sessionStore.Save(r.Context(), newSessionID, *session, ttl); err != nil {
			b.logger.Error(err, "failed to save rotated session")
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		// Best-effort delete of the old session ID
		_ = b.sessionStore.Delete(r.Context(), sessionID)

		freshCookie, err = b.encryptString(newSessionID)
		if err != nil {
			b.logger.Error(err, "failed to encrypt rotated session ID")
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		logEmail = session.Email
	}

	secure := isHTTPS(r)
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    freshCookie,
		Path:     cookiePath(),
		MaxAge:   int(b.sessionDuration().Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     authCompletedCookie,
		Value:    "1",
		Path:     cookiePath(),
		MaxAge:   60,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})

	b.clearReturnPage(w)

	b.logger.Info("session cookie set via /auth/complete", "email", logEmail, "secure", secure, "cookieLen", len(freshCookie))

	err := writeCallbackRedirect(w, rememberedReturnPage(r))
	if err != nil {
		b.logger.Error(err, "failed to write callback redirect response")
	}
}

// deleteSession removes the session from the server-side store.
// In cookie-only mode this is a no-op — clearing the cookie suffices.
func (b *baseAuth) deleteSession(r *http.Request) {
	if b.sessionStore == nil {
		return
	}
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return
	}
	id, err := b.decryptString(cookie.Value)
	if err != nil {
		return
	}
	if err := b.sessionStore.Delete(r.Context(), id); err != nil {
		b.logger.V(1).Info("failed to delete session from store", "error", err)
	}
}

func (b *baseAuth) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     cookiePath(),
		MaxAge:   -1,
		HttpOnly: true,
	})
}

func (b *baseAuth) setStateCookie(w http.ResponseWriter, r *http.Request) (string, error) {
	state, err := generateRandomString(32)
	if err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     stateCookieName,
		Value:    state,
		Path:     cookiePath(),
		MaxAge:   300,
		HttpOnly: true,
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
	return state, nil
}

func (b *baseAuth) validateStateCookie(r *http.Request) error {
	stateCookie, err := r.Cookie(stateCookieName)
	if err != nil {
		return fmt.Errorf("missing state cookie")
	}
	if r.URL.Query().Get("state") != stateCookie.Value {
		return fmt.Errorf("invalid state")
	}
	return nil
}

func (b *baseAuth) clearStateCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     stateCookieName,
		Value:    "",
		Path:     cookiePath(),
		MaxAge:   -1,
		HttpOnly: true,
	})
}

func (b *baseAuth) getSession(r *http.Request) (*sessionData, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil, err
	}

	session, err := b.decryptSession(r.Context(), cookie.Value)
	if err != nil {
		return nil, err
	}

	// Checked here rather than in decryptSessionData so it covers the
	// server-side store path too, which does not go through that function.
	if session.Version != currentSessionVersion {
		return nil, fmt.Errorf("session layout %d is stale (current %d), re-authentication required",
			session.Version, currentSessionVersion)
	}

	// In server-side mode the store handles TTL-based expiry. In cookie-only
	// mode this is the primary expiry check.
	if time.Now().Unix() > session.Expiry {
		return nil, fmt.Errorf("session expired")
	}

	return session, nil
}

// encryptSessionData marshals and AES-GCM encrypts full session data for
// cookie-only mode (no server-side store). This is the pre-Valkey behaviour.
func (b *baseAuth) encryptSessionData(session sessionData) (string, error) {
	data, err := json.Marshal(session)
	if err != nil {
		return "", fmt.Errorf("failed to marshal session: %w", err)
	}
	sealed, err := sealGCM(b.gcm, data)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(sealed), nil
}

// decryptSessionData decrypts and unmarshals full session data from a
// cookie-only mode token.
func (b *baseAuth) decryptSessionData(encrypted string) (*sessionData, error) {
	data, err := base64.URLEncoding.DecodeString(encrypted)
	if err != nil {
		return nil, err
	}
	plaintext, err := openGCM(b.gcm, data)
	if err != nil {
		return nil, err
	}
	var session sessionData
	if err := json.Unmarshal(plaintext, &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}
	return &session, nil
}

func (b *baseAuth) encryptSession(ctx context.Context, session sessionData) (string, error) {
	// Cookie-only mode: encrypt full session data directly into the cookie
	if b.sessionStore == nil {
		return b.encryptSessionData(session)
	}

	// Server-side mode: generate a random session ID and store data in Valkey
	sessionID, err := generateRandomString(32)
	if err != nil {
		return "", fmt.Errorf("failed to generate session ID: %w", err)
	}

	ttl := time.Duration(session.Expiry-time.Now().Unix()) * time.Second
	if ttl <= 0 {
		ttl = b.sessionDuration()
	}
	if err := b.sessionStore.Save(ctx, sessionID, session, ttl); err != nil {
		return "", fmt.Errorf("failed to save session: %w", err)
	}

	// AES-GCM encrypt only the session ID (not the full session data)
	return b.encryptString(sessionID)
}

// encryptString encrypts a plaintext string using AES-GCM and returns a base64url-encoded ciphertext.
func (b *baseAuth) encryptString(plaintext string) (string, error) {
	sealed, err := sealGCM(b.gcm, []byte(plaintext))
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(sealed), nil
}

func (b *baseAuth) decryptSession(ctx context.Context, encrypted string) (*sessionData, error) {
	// Cookie-only mode: decrypt full session data from the cookie
	if b.sessionStore == nil {
		return b.decryptSessionData(encrypted)
	}

	// Server-side mode: decrypt the session ID, then load from store
	sessionID, err := b.decryptString(encrypted)
	if err != nil {
		return nil, err
	}

	session, err := b.sessionStore.Load(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("session store load failed: %w", err)
	}

	return session, nil
}

// decryptString decrypts a base64url-encoded AES-GCM ciphertext and returns the plaintext string.
func (b *baseAuth) decryptString(encrypted string) (string, error) {
	data, err := base64.URLEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}
	plaintext, err := openGCM(b.gcm, data)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// writeCallbackRedirect sends a 200 response with a meta-refresh redirect.
// This is used instead of http.Redirect (302) in OAuth callbacks because some
// reverse proxies / ingress controllers strip Set-Cookie headers from redirect
// responses, preventing the browser from storing the session cookie.
func writeCallbackRedirect(w http.ResponseWriter, target string) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err := fmt.Fprintf(w, `<!DOCTYPE html><html><head><meta http-equiv="refresh" content="0;url=%s"></head>`+
		`<body>Redirecting...</body></html>`, html.EscapeString(target))
	return err
}

func generateRandomString(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
