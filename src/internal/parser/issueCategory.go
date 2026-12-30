package parser

import (
	"regexp"

	api "renovate-operator/api/v1alpha1"
)

// issueCategoryRule maps the messages a pattern matches to a category.
type issueCategoryRule struct {
	category api.LogIssueCategory
	pattern  *regexp.Regexp
}

// standaloneWord wraps alternatives so they match only as a word of their own: not inside a
// package, branch or file name, whose parts are joined by "-", "/", ".", "@" or "_". A plain
// \b treats "-" as a boundary, so \bconfig\b would also match "eslint-config-preset" or the
// branch "renovate/eslint-config-preset-2.x".
func standaloneWord(alternatives string) string {
	return `(?:^|[^\w./@-])(?:` + alternatives + `)(?:[^\w./@-]|$)`
}

// issueCategoryRules are tried in order and the first match wins. The order resolves
// messages that fit several categories:
//   - deprecation first, so "config option X is deprecated" is a deprecation
//   - lookup before config and platform, so a failed lookup is filed as a lookup failure
//     whatever the package is called ("eslint-config-preset", "js-tokens")
//
// Words that also occur in package names only count as a word of their own (standaloneWord),
// and the bare words "token" and "registry" are not matched at all: "Unexpected token < in
// JSON" is no platform error, and "Registry rate limit reached" is a platform limit, not a
// lookup failure.
//
// The patterns match Renovate's own wording (see issueCategory_test.go for the messages they
// were written against). A message none of them matches is LogIssueCategoryOther.
var issueCategoryRules = []issueCategoryRule{
	{api.LogIssueCategoryDeprecation, regexp.MustCompile(`(?i)deprecat|no longer supported|will be removed`)},
	{api.LogIssueCategoryLookup, regexp.MustCompile(`(?i)\blook ?ups?\b|datasource|package file`)},
	{api.LogIssueCategoryConfig, regexp.MustCompile(`(?i)` + standaloneWord(`config(?:uration)?|presets?`) + `|renovate\.json5?`)},
	{api.LogIssueCategoryPlatform, regexp.MustCompile(`(?i)rate.?limit|authenticat|unauthori[sz]ed|forbidden|\b40[13]\b|permission|not accessible|bad credentials`)},
	{api.LogIssueCategoryBranches, regexp.MustCompile(`(?i)branch|artifact|lock ?file|rebase|conflict|command failed|npm ERR`)},
}

// categorizeIssue returns the category of a warning or error message.
func categorizeIssue(message string) api.LogIssueCategory {
	if message == "" {
		return api.LogIssueCategoryOther
	}
	for _, rule := range issueCategoryRules {
		if rule.pattern.MatchString(message) {
			return rule.category
		}
	}
	return api.LogIssueCategoryOther
}
