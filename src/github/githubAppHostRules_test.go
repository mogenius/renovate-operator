package github

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestBuildHostRulesConfigScopesEachTokenToItsAccount(t *testing.T) {
	data, err := BuildHostRulesConfig("https://ghe.example.com/api/v3/", []InstallationToken{
		{Account: "org-a", Token: "ghs_a"},
		{Account: "presets", Token: "ghs_p"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var cfg struct {
		HostRules []map[string]string `json:"hostRules"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("config is not valid JSON: %v", err)
	}
	want := []map[string]string{
		{"matchHost": "https://ghe.example.com/api/v3/repos/org-a/", "hostType": "github", "token": "ghs_a"},
		{"matchHost": "https://ghe.example.com/api/v3/repos/presets/", "hostType": "github", "token": "ghs_p"},
	}
	if len(cfg.HostRules) != len(want) {
		t.Fatalf("expected %d rules, got %v", len(want), cfg.HostRules)
	}
	for i := range want {
		for k, v := range want[i] {
			if cfg.HostRules[i][k] != v {
				t.Errorf("rule %d: expected %s=%q, got %q", i, k, v, cfg.HostRules[i][k])
			}
		}
	}
}

func TestBuildHostRulesConfigWithoutTokensRendersEmptyList(t *testing.T) {
	data, err := BuildHostRulesConfig("https://api.github.com", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != EmptyHostRulesConfig {
		t.Errorf("expected an empty hostRules list, got %s", data)
	}
}

func TestMintInstallationTokenCallsTheInstallationEndpoint(t *testing.T) {
	_, pemString, err := generateTestRSAKey()
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}
	expires := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	var gotURL, gotAuth, gotBody, gotContentType string
	httpClient := &http.Client{Transport: &mockRoundTripper{responseFunc: func(req *http.Request) (*http.Response, error) {
		gotURL = req.Method + " " + req.URL.String()
		gotAuth = req.Header.Get("Authorization")
		gotContentType = req.Header.Get("Content-Type")
		if req.Body != nil {
			b, _ := io.ReadAll(req.Body)
			gotBody = string(b)
		}
		body := `{"token":"ghs_minted","expires_at":"` + expires.Format(time.RFC3339) + `"}`
		return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	}}}

	token, exp, err := NewInstallationTokenMinter(httpClient).MintInstallationToken("42", "7", pemString, "https://api.github.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "ghs_minted" || !exp.Equal(expires) {
		t.Errorf("expected ghs_minted expiring %s, got %q expiring %s", expires, token, exp)
	}
	if gotURL != "POST https://api.github.com/app/installations/7/access_tokens" {
		t.Errorf("unexpected request %q", gotURL)
	}
	if !strings.HasPrefix(gotAuth, "Bearer ") {
		t.Errorf("expected an App JWT, got %q", gotAuth)
	}
	if gotBody != `{"permissions":{"contents":"read","metadata":"read"}}` || gotContentType != "application/json" {
		t.Errorf("shared tokens must be scoped to read access, got body %q with content type %q", gotBody, gotContentType)
	}
}

func TestHostRulesConfigTokensReadsTheTokenOfEachAccount(t *testing.T) {
	data, err := BuildHostRulesConfig("https://api.github.com/", []InstallationToken{
		{Account: "Org-A", Token: "ghs_a"},
		{Account: "presets", Token: "ghs_p"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := HostRulesConfigTokens("https://api.github.com/", data, []string{"Org-A", "presets", "missing"})
	if len(got) != 2 || got["Org-A"] != "ghs_a" || got["presets"] != "ghs_p" {
		t.Errorf("expected the tokens of Org-A and presets, got %v", got)
	}
	if got := HostRulesConfigTokens("https://api.github.com", []byte(EmptyHostRulesConfig), []string{"Org-A"}); len(got) != 0 {
		t.Errorf("expected no tokens from the empty config, got %v", got)
	}
}

func TestCreateGithubAppTokenRequestsEveryPermissionOfTheApp(t *testing.T) {
	_, pemString, err := generateTestRSAKey()
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}
	var gotBody []byte
	httpClient := &http.Client{Transport: &mockRoundTripper{responseFunc: func(req *http.Request) (*http.Response, error) {
		if req.Body != nil {
			gotBody, _ = io.ReadAll(req.Body)
		}
		body := `{"token":"ghs_job","expires_at":"2030-01-02T03:04:05Z"}`
		return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	}}}
	g := &githubappToken{httpClient: httpClient}

	if _, err := g.CreateGithubAppToken("42", "7", pemString, "https://api.github.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(gotBody) != 0 {
		t.Errorf("a RenovateJob's own token must not be scoped down, got body %q", gotBody)
	}
}

func TestHostRulesConfigWithoutDropsOnlyTheRuleOfTheAccount(t *testing.T) {
	config, err := BuildHostRulesConfig("https://api.github.com", []InstallationToken{
		{Account: "org-a", Token: "ghs_a"},
		{Account: "presets", Token: "ghs_p"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	data, err := HostRulesConfigWithout("https://api.github.com/", config, "org-a")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	tokens := HostRulesConfigTokens("https://api.github.com", data, []string{"org-a", "presets"})
	if _, ok := tokens["org-a"]; ok || tokens["presets"] != "ghs_p" || len(tokens) != 1 {
		t.Fatalf("expected only the presets rule, got %v", tokens)
	}
}
