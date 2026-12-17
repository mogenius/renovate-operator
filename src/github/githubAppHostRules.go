package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-logr/logr"
)

// HostRulesConfigFileKey is the key of the generated hostRules Secret that holds
// the Renovate additional config file. Renovate picks the parser by extension.
const HostRulesConfigFileKey = "host-rules.json"

// EmptyHostRulesConfig is the valid config the hostRules Secret holds while no
// token is shared.
const EmptyHostRulesConfig = `{"hostRules":[]}`

// SharedTokenPermissions scope every shared token to read access.
var SharedTokenPermissions = map[string]string{
	"contents": "read",
	"metadata": "read",
}

// InstallationTokenMinter mints installation access tokens of a GitHub App.
type InstallationTokenMinter interface {
	MintInstallationToken(appID, installationID, pem, githubApi string) (token string, expiresAt time.Time, err error)
}

// NewInstallationTokenMinter returns a minter that calls the GitHub API with
// httpClient.
func NewInstallationTokenMinter(httpClient *http.Client) InstallationTokenMinter {
	return &githubappToken{httpClient: httpClient, logger: logr.Discard()}
}

// MintInstallationToken mints a token scoped to SharedTokenPermissions.
func (g *githubappToken) MintInstallationToken(appID, installationID, pemString, githubApi string) (string, time.Time, error) {
	return g.createGithubAppTokenDetailed(appID, installationID, pemString, githubApi, SharedTokenPermissions)
}

// InstallationToken is a minted token of the installation on Account.
type InstallationToken struct {
	Account string
	Token   string
}

type hostRule struct {
	MatchHost string `json:"matchHost"`
	HostType  string `json:"hostType"`
	Token     string `json:"token"`
}

type hostRulesConfig struct {
	HostRules []hostRule `json:"hostRules"`
}

// BuildHostRulesConfig renders a Renovate config holding one hostRule per
// token, each scoped to the repositories of its account on githubApi.
// Renovate prefers the longest matching matchHost, so "<api>/repos/<account>/"
// lets every account's token apply only to that account's repositories while
// all of them share the API host.
func BuildHostRulesConfig(githubApi string, tokens []InstallationToken) ([]byte, error) {
	api := strings.TrimRight(githubApi, "/")
	cfg := hostRulesConfig{HostRules: make([]hostRule, 0, len(tokens))}
	for _, t := range tokens {
		cfg.HostRules = append(cfg.HostRules, hostRule{MatchHost: apiMatchHost(api, t.Account), HostType: "github", Token: t.Token})
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal host rules: %w", err)
	}
	return data, nil
}

// HostRulesConfigTokens returns the tokens of accounts in a config rendered by
// BuildHostRulesConfig, keyed by login.
func HostRulesConfigTokens(githubApi string, config []byte, accounts []string) map[string]string {
	var cfg hostRulesConfig
	if err := json.Unmarshal(config, &cfg); err != nil {
		return nil
	}
	api := strings.TrimRight(githubApi, "/")
	byMatchHost := make(map[string]string, len(cfg.HostRules))
	for _, rule := range cfg.HostRules {
		byMatchHost[rule.MatchHost] = rule.Token
	}
	tokens := make(map[string]string, len(accounts))
	for _, account := range accounts {
		if token, ok := byMatchHost[apiMatchHost(api, account)]; ok && token != "" {
			tokens[account] = token
		}
	}
	return tokens
}

// InstallationHostRulesConfigKey is the Secret key of the config a RenovateJob
// of the installation mounts: every shared rule except the installation's own.
func InstallationHostRulesConfigKey(installationID string) string {
	return "host-rules-" + installationID + ".json"
}

// HostRulesConfigWithout returns config without the rule of account. A job's
// own installation keeps its full token: the shared token is read-only and,
// matching a longer host, would otherwise replace it for the job's own repos.
func HostRulesConfigWithout(githubApi string, config []byte, account string) ([]byte, error) {
	var cfg hostRulesConfig
	if err := json.Unmarshal(config, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse host rules: %w", err)
	}
	own := apiMatchHost(strings.TrimRight(githubApi, "/"), account)
	rules := make([]hostRule, 0, len(cfg.HostRules))
	for _, rule := range cfg.HostRules {
		if rule.MatchHost != own {
			rules = append(rules, rule)
		}
	}
	data, err := json.Marshal(hostRulesConfig{HostRules: rules})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal host rules: %w", err)
	}
	return data, nil
}

func apiMatchHost(api, login string) string {
	return api + "/repos/" + login + "/"
}
