package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/go-logr/logr"
	"golang.org/x/oauth2/github"
)

func TestNextPageURL(t *testing.T) {
	tests := []struct {
		name string
		link string
		want string
	}{
		{
			name: "no header",
			link: "",
			want: "",
		},
		{
			name: "next and last as GitHub sends them",
			link: `<https://api.github.com/user/teams?per_page=100&page=2>; rel="next", ` +
				`<https://api.github.com/user/teams?per_page=100&page=5>; rel="last"`,
			want: "https://api.github.com/user/teams?per_page=100&page=2",
		},
		{
			// The last page has prev/first but no next, which is what terminates
			// the loop in fetchAllPages.
			name: "last page has no next",
			link: `<https://api.github.com/user/teams?per_page=100&page=4>; rel="prev", ` +
				`<https://api.github.com/user/teams?per_page=100&page=1>; rel="first"`,
			want: "",
		},
		{
			name: "next is not the first entry",
			link: `<https://api.github.com/user/orgs?page=1>; rel="first", <https://api.github.com/user/orgs?page=3>; rel="next"`,
			want: "https://api.github.com/user/orgs?page=3",
		},
		{
			name: "unquoted rel is accepted",
			link: `<https://api.github.com/user/orgs?page=2>; rel=next`,
			want: "https://api.github.com/user/orgs?page=2",
		},
		{
			// "nextish" must not be mistaken for "next".
			name: "similar rel value is not matched",
			link: `<https://api.github.com/user/orgs?page=2>; rel="nextish"`,
			want: "",
		},
		{
			name: "malformed entry is ignored",
			link: `https://api.github.com/user/orgs?page=2; rel="next"`,
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nextPageURL(tt.link); got != tt.want {
				t.Errorf("nextPageURL(%q) = %q, want %q", tt.link, got, tt.want)
			}
		})
	}
}

// newTestGitHubOAuth returns a provider whose requests go to the given handler.
func newTestGitHubOAuth(t *testing.T, handler http.Handler) (*GitHubOAuth, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	return &GitHubOAuth{
		logger:     logr.Discard(),
		httpClient: srv.Client(),
		apiBaseURL: srv.URL,
	}, srv
}

// TestFetchAllPagesFollowsLinkHeader covers the case the single-request version
// silently truncated: a user with more memberships than fit on one page.
func TestFetchAllPagesFollowsLinkHeader(t *testing.T) {
	type org struct {
		Login string `json:"login"`
	}

	var srv *httptest.Server
	requests := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		page := r.URL.Query().Get("page")
		switch page {
		case "", "1":
			w.Header().Set("Link", fmt.Sprintf(`<%s/orgs?page=2>; rel="next"`, srv.URL))
			_, _ = w.Write([]byte(`[{"login":"org-a"},{"login":"org-b"}]`))
		case "2":
			// Final page: no Link header at all.
			_, _ = w.Write([]byte(`[{"login":"org-c"}]`))
		default:
			t.Errorf("unexpected page %q requested", page)
		}
	})

	provider, server := newTestGitHubOAuth(t, handler)
	srv = server

	orgs, err := fetchAllPages[org](provider, "token", srv.URL+"/orgs")
	if err != nil {
		t.Fatalf("fetchAllPages failed: %v", err)
	}

	got := make([]string, 0, len(orgs))
	for _, o := range orgs {
		got = append(got, o.Login)
	}
	want := []string{"org-a", "org-b", "org-c"}
	if !slices.Equal(got, want) {
		t.Errorf("orgs = %v, want %v", got, want)
	}
	if requests != 2 {
		t.Errorf("made %d requests, want 2", requests)
	}
}

// TestFetchAllPagesStopsAtPageLimit ensures a server that always advertises a
// next page cannot make one login loop forever, and that hitting the bound is an
// error rather than a truncated membership list.
func TestFetchAllPagesStopsAtPageLimit(t *testing.T) {
	type item struct {
		Login string `json:"login"`
	}

	var srv *httptest.Server
	requests := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Link", fmt.Sprintf(`<%s/orgs?page=next>; rel="next"`, srv.URL))
		_, _ = w.Write([]byte(`[{"login":"org"}]`))
	})

	provider, server := newTestGitHubOAuth(t, handler)
	srv = server

	if _, err := fetchAllPages[item](provider, "token", srv.URL+"/orgs"); err == nil {
		t.Fatal("expected an error when the page limit is exceeded, got nil")
	}
	if requests != maxGitHubPages {
		t.Errorf("made %d requests, want the %d page cap", requests, maxGitHubPages)
	}
}

// TestFetchGitHubGroupsFailsInsteadOfDowngrading pins the rule that a failed
// membership lookup must not produce a partial group list: the caller refuses to
// create a session, rather than minting one that quietly lacks access.
func TestFetchGitHubGroupsFailsInsteadOfDowngrading(t *testing.T) {
	provider := &GitHubOAuth{
		logger:     logr.Discard(),
		httpClient: &http.Client{Transport: forbiddenTransport{}},
		apiBaseURL: "https://api.github.com",
	}

	groups, err := provider.fetchGitHubGroups("token")
	if err == nil {
		t.Fatal("expected an error when membership cannot be determined, got nil")
	}
	if groups != nil {
		t.Errorf("groups = %v, want nil so no partial set can be used", groups)
	}
}

// forbiddenTransport answers every request with 403, standing in for GitHub
// refusing the read:org scope.
type forbiddenTransport struct{}

func (forbiddenTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusForbidden,
		Body:       http.NoBody,
		Header:     make(http.Header),
		Request:    r,
	}, nil
}

func TestResolveGitHubEndpoints(t *testing.T) {
	tests := []struct {
		name      string
		baseURL   string
		apiURL    string
		wantAuth  string
		wantToken string
		wantAPI   string
		wantErr   bool
	}{
		{
			name:      "empty defaults to github.com",
			wantAuth:  github.Endpoint.AuthURL,
			wantToken: github.Endpoint.TokenURL,
			wantAPI:   "https://api.github.com",
		},
		{
			name:      "explicit github.com",
			baseURL:   "https://github.com/",
			wantAuth:  github.Endpoint.AuthURL,
			wantToken: github.Endpoint.TokenURL,
			wantAPI:   "https://api.github.com",
		},
		{
			name:      "enterprise server derives /api/v3",
			baseURL:   "https://github.example.com/",
			wantAuth:  "https://github.example.com/login/oauth/authorize",
			wantToken: "https://github.example.com/login/oauth/access_token",
			wantAPI:   "https://github.example.com/api/v3",
		},
		{
			name:      "api override for GHE.com",
			baseURL:   "https://acme.ghe.com",
			apiURL:    "https://api.acme.ghe.com/",
			wantAuth:  "https://acme.ghe.com/login/oauth/authorize",
			wantToken: "https://acme.ghe.com/login/oauth/access_token",
			wantAPI:   "https://api.acme.ghe.com",
		},
		{name: "http base rejected", baseURL: "http://github.example.com", wantErr: true},
		{name: "relative base rejected", baseURL: "github.example.com", wantErr: true},
		{name: "query rejected", baseURL: "https://github.example.com/?x=1", wantErr: true},
		{name: "credentials rejected", baseURL: "https://u:p@github.example.com", wantErr: true},
		{name: "http api rejected", baseURL: "https://github.example.com", apiURL: "http://github.example.com/api/v3", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			endpoint, api, err := resolveGitHubEndpoints(tt.baseURL, tt.apiURL)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %+v and %q", endpoint, api)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if endpoint.AuthURL != tt.wantAuth || endpoint.TokenURL != tt.wantToken {
				t.Errorf("endpoint = %s / %s, want %s / %s", endpoint.AuthURL, endpoint.TokenURL, tt.wantAuth, tt.wantToken)
			}
			if api != tt.wantAPI {
				t.Errorf("api = %q, want %q", api, tt.wantAPI)
			}
		})
	}
}

// TestGitHubOAuthCallsConfiguredAPI pins that every REST call goes to the
// configured API base, so nothing still reaches api.github.com on GHES.
func TestGitHubOAuthCallsConfiguredAPI(t *testing.T) {
	var paths []string
	provider, srv := newTestGitHubOAuth(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/api/v3/user":
			_, _ = w.Write([]byte(`{"login":"octocat","name":"","email":""}`))
		case "/api/v3/user/emails":
			_, _ = w.Write([]byte(`[{"email":"octo@example.com","primary":true,"verified":true}]`))
		case "/api/v3/user/orgs":
			_, _ = w.Write([]byte(`[{"login":"acme"}]`))
		case "/api/v3/user/teams":
			_, _ = w.Write([]byte(`[{"slug":"devs","organization":{"login":"acme"}}]`))
		case "/api/v3/applications/client-id/token":
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	provider.apiBaseURL = srv.URL + "/api/v3"
	provider.oauth2Config.ClientID = "client-id"

	if _, _, _, err := provider.fetchGitHubUser("token"); err != nil {
		t.Fatalf("fetchGitHubUser: %v", err)
	}
	if _, err := provider.fetchGitHubGroups("token"); err != nil {
		t.Fatalf("fetchGitHubGroups: %v", err)
	}
	provider.revokeGitHubToken("token")

	want := []string{
		"GET /api/v3/user",
		"GET /api/v3/user/emails",
		"GET /api/v3/user/orgs",
		"GET /api/v3/user/teams",
		"DELETE /api/v3/applications/client-id/token",
	}
	if !slices.Equal(paths, want) {
		t.Errorf("requests = %v, want %v", paths, want)
	}
}
