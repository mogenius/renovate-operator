package ui

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
)

const (
	returnPageCookieName = "login_return_to"
	returnPageParam      = "return_to"
	// maxReturnPageLength keeps the encoded cookie well below maxCookieSize.
	maxReturnPageLength = 2048
)

// isReturnablePage lists the pages a login may end on. An allowlist, so a crafted
// login link can reach neither another host nor an endpoint like /auth/logout.
func isReturnablePage(path string) bool {
	switch path {
	case "/", "/index.html", "/logs", "/setup":
		return true
	}
	return false
}

// sanitizeReturnPage returns the page, including its query, that a login may
// redirect to, or "" when target is not one of the UI's own pages. The path in
// target carries the base path, as the browser sees it.
func sanitizeReturnPage(target string) string {
	if target == "" || len(target) > maxReturnPageLength {
		return ""
	}
	parsed, err := url.Parse(target)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" {
		return ""
	}
	path, underBasePath := strings.CutPrefix(parsed.Path, BasePath())
	if !underBasePath || !isReturnablePage(path) {
		return ""
	}
	page := withBase(path)
	if parsed.RawQuery != "" {
		page += "?" + parsed.RawQuery
	}
	return page
}

// loginURLReturningTo is the login URL for a request that needs a session first.
func loginURLReturningTo(r *http.Request) string {
	loginURL := withBase("/auth/login")
	if page := sanitizeReturnPage(r.URL.RequestURI()); page != "" {
		loginURL += "?" + returnPageParam + "=" + url.QueryEscape(page)
	}
	return loginURL
}

// rememberReturnPage stores the page the login was started from until
// /auth/complete. A login without one clears what an abandoned login left behind.
func (b *baseAuth) rememberReturnPage(w http.ResponseWriter, r *http.Request) {
	page := sanitizeReturnPage(r.URL.Query().Get(returnPageParam))
	if page == "" {
		b.clearReturnPage(w)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     returnPageCookieName,
		Value:    base64.RawURLEncoding.EncodeToString([]byte(page)),
		Path:     cookiePath(),
		MaxAge:   300,
		HttpOnly: true,
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (b *baseAuth) clearReturnPage(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     returnPageCookieName,
		Value:    "",
		Path:     cookiePath(),
		MaxAge:   -1,
		HttpOnly: true,
	})
}

// rememberedReturnPage returns the page to show after the login, the dashboard
// by default. The cookie is validated again because the browser controls it.
func rememberedReturnPage(r *http.Request) string {
	if cookie, err := r.Cookie(returnPageCookieName); err == nil {
		if decoded, err := base64.RawURLEncoding.DecodeString(cookie.Value); err == nil {
			if page := sanitizeReturnPage(string(decoded)); page != "" {
				return page
			}
		}
	}
	return withBase("/")
}
