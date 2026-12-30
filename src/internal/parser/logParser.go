package parser

import (
	"cmp"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"

	api "renovate-operator/api/v1alpha1"
)

// MaxPRDetails is the maximum number of individual PR details stored to prevent CRD bloat.
const MaxPRDetails = 100

// MaxLogIssues is the maximum number of individual log issue messages stored.
const MaxLogIssues = 20

// MaxIssueMessageLen is the maximum length of a single issue message.
const MaxIssueMessageLen = 256

// MaxAbandonedDependencies is the maximum number of abandoned dependency names stored.
const MaxAbandonedDependencies = 50

// abandonedStatsMsg is the debug line Renovate logs once per repository when
// abandonmentThreshold flagged packages; its fields are {datasource: {package: lastRelease}}.
// Without debug logs the same packages are read from the "Printing report" line.
const abandonedStatsMsg = "Abandoned package statistics"

// renovateResultRepositoryChanged is Renovate's "Repository finished" result when it
// aborted the run because the repository changed while it was being renovated.
const renovateResultRepositoryChanged = "repository-changed"

// LogParseResult contains the result of parsing Renovate logs.
type LogParseResult struct {
	HasIssues            bool            // true if any WARN (level 40) or ERROR (level 50) found
	RenovateResultStatus *string         // nil = unknown; "Disabled", "No Config", "Onboarding Closed", or raw result string
	PRActivity           *api.PRActivity // nil when logs are empty/unparseable or the run aborted before branch processing ("repository-changed"), non-nil (possibly zero counts) otherwise
	LogIssues            *api.LogIssues  // nil when logs are empty/unparseable, non-nil when logs were parsed successfully
}

// renovateLogEntry represents a single line in Renovate's JSON log output.
type renovateLogEntry struct {
	Level int    `json:"level"`
	Msg   string `json:"msg"`
}

type repositoryFinishedEntry struct {
	Msg    string `json:"msg"`
	Result string `json:"result,omitempty"`
	Status string `json:"status,omitempty"`
}

// prCreatingEntry is a targeted partial-unmarshal struct for "Creating PR" messages.
// Renovate's PR worker logs the title as "prTitle"; the GitHub and Bitbucket platform
// clients log a second "Creating PR" line with "title".
type prCreatingEntry struct {
	Msg     string `json:"msg"`
	Branch  string `json:"branch"`
	PRTitle string `json:"prTitle"`
	Title   string `json:"title"`
}

// prUnchangedEntry is a targeted partial-unmarshal struct for "does not need updating" messages.
type prUnchangedEntry struct {
	Msg    string `json:"msg"`
	Branch string `json:"branch"`
}

// gitPushEntry is a targeted partial-unmarshal struct for "git push" messages containing PR URLs.
type gitPushEntry struct {
	Msg    string `json:"msg"`
	Branch string `json:"branch"`
	Result struct {
		RemoteMessages struct {
			All []string `json:"all"`
		} `json:"remoteMessages"`
	} `json:"result"`
}

// prResultEntry is a targeted partial-unmarshal struct for "PR created" / "PR updated" / "PR automerged"
// messages (level 30) which contain the PR number and title after the PR is changed on the forge.
type prResultEntry struct {
	Msg     string `json:"msg"`
	Branch  string `json:"branch"`
	PR      int    `json:"pr"`
	PRTitle string `json:"prTitle"`
}

// branchSummaryItem represents a single branch in either "branches info extended" or
// "Printing report" — both message types use identical fields.
type branchSummaryItem struct {
	BranchName string `json:"branchName"`
	PRNo       *int   `json:"prNo"` // pointer because null means no PR
	PRTitle    string `json:"prTitle"`
	Result     string `json:"result"`
}

// branchesInfoEntry is a targeted partial-unmarshal struct for "branches info extended" (level 20)
// which contains a complete list of all branches Renovate knows about, including skipped ones.
type branchesInfoEntry struct {
	Msg          string              `json:"msg"`
	BranchesInfo []branchSummaryItem `json:"branchesInformation"`
}

// reportDependency picks the fields of a looked-up dependency in the report that
// identify it and carry Renovate's abandonmentThreshold verdict.
type reportDependency struct {
	Datasource  string `json:"datasource"`
	PackageName string `json:"packageName"`
	DepName     string `json:"depName"`
	IsAbandoned bool   `json:"isAbandoned"`
}

// reportRepositoryItem represents a single repository in the "Printing report" final report.
type reportRepositoryItem struct {
	Branches []branchSummaryItem `json:"branches"`
	// PackageFiles is keyed by manager and holds the dependencies after lookup — the
	// data Renovate's Dependency Dashboard reads. It is empty when the run stopped
	// before the lookup finished.
	PackageFiles map[string][]struct {
		Deps []reportDependency `json:"deps"`
	} `json:"packageFiles"`
}

// reportMsg is the message of the line carrying Renovate's final report.
const reportMsg = "Printing report"

// reportEntry is the "Printing report" line produced when RENOVATE_REPORT_TYPE=logging
// is set. It embeds the log envelope so the line, the longest in the log, is decoded
// once instead of once for the envelope and again for the report.
type reportEntry struct {
	renovateLogEntry
	Report struct {
		Repositories map[string]reportRepositoryItem `json:"repositories"`
	} `json:"report"`
}

var (
	// prURLRegex matches PR/MR URLs from GitHub (/pull/N), Forgejo (/pulls/N), and GitLab (/merge_requests/N).
	prURLRegex = regexp.MustCompile(`https?://[^\s"]+/(?:pulls|pull|merge_requests)/(\d+)`)
	// prNumberRegex extracts the PR number from "Pull Request #N does not need updating" messages.
	prNumberRegex = regexp.MustCompile(`Pull Request #(\d+)`)
	// actionOrder defines the sort priority for PR actions (lower = sorted first).
	actionOrder = map[api.PRAction]int{api.PRActionAutomerged: 0, api.PRActionCreated: 1, api.PRActionUpdated: 2, api.PRActionNeedsApproval: 3, api.PRActionUnchanged: 4}
)

// ParseRenovateLogs parses Renovate JSON logs (NDJSON format) and detects warnings/errors,
// repository config status, and PR activity.
// Returns HasIssues=true if any log entry has level >= 40 (WARN or ERROR).
// Returns RenovateResultStatus based on the "Repository finished" result field.
// Returns PRActivity with counts and per-PR details extracted from log messages.
func ParseRenovateLogs(logs string) *LogParseResult {
	result := &LogParseResult{
		HasIssues: false,
	}

	if logs == "" {
		return result
	}

	// Per-branch map for accumulating PR details (last-write-wins for action)
	branchMap := make(map[string]*api.PRDetail)
	parsedAnyLine := false

	// Issue accumulation
	var warnCount, errorCount int
	var categoryCounts map[api.LogIssueCategory]int
	var hasConfigMigration, hasDebugLog bool
	var issues []api.LogIssue
	seenMessages := make(map[string]bool)
	issuesTruncated := false
	abandoned := make(map[string]bool)
	reportAbandoned := make(map[string]bool)
	hasReportedDeps := false

	// strings.Lines has no line length limit: the report and debug lines carrying every
	// dependency can exceed bufio.Scanner's buffer, which would end the scan early.
	for line := range strings.Lines(logs) {
		// Convert once: every json.Unmarshal of a string line would copy it again.
		data := []byte(line)
		var entry renovateLogEntry
		var rpt *reportEntry
		var err error
		if strings.Contains(line, reportMsg) {
			rpt = &reportEntry{}
			err = json.Unmarshal(data, rpt)
			entry = rpt.renovateLogEntry
		} else {
			err = json.Unmarshal(data, &entry)
		}
		if err != nil {
			// Line is not valid JSON, skip it
			continue
		}

		parsedAnyLine = true

		// Renovate log levels: 10=trace, 20=debug, 30=info, 40=warn, 50=error, 60=fatal
		if entry.Level >= 40 {
			result.HasIssues = true
			if entry.Level >= 50 {
				errorCount++
			} else {
				warnCount++
			}
			// Classified on the whole message, before it is cut, and for every line, so the
			// per-category counts add up to warnCount + errorCount.
			category := categorizeIssue(entry.Msg)
			if categoryCounts == nil {
				categoryCounts = make(map[api.LogIssueCategory]int)
			}
			categoryCounts[category]++
			msg := entry.Msg
			if len(msg) > MaxIssueMessageLen {
				msg = msg[:MaxIssueMessageLen] + "…"
			}
			if msg != "" && !seenMessages[msg] {
				seenMessages[msg] = true
				if len(issues) < MaxLogIssues {
					issues = append(issues, api.LogIssue{Level: entry.Level, Message: msg, Category: category})
				} else {
					issuesTruncated = true
				}
			}
		}

		// Config migration detection: Renovate emits these at debug level (20) only.
		// Track whether debug logs are present at all so callers can distinguish
		// "clean" from "unknown" when debug logging was disabled.
		if entry.Level == 20 {
			hasDebugLog = true
			if entry.Msg == "Config migration necessary" ||
				strings.HasPrefix(entry.Msg, "Config migration needed but") {
				hasConfigMigration = true
			}
		}

		// Dispatch by message type (mutually exclusive)
		switch {
		case entry.Msg == abandonedStatsMsg:
			collectAbandoned(data, abandoned)

		case entry.Msg == "Repository finished":
			var finished repositoryFinishedEntry
			if err := json.Unmarshal(data, &finished); err == nil {
				switch finished.Result {
				case "disabled-by-config":
					result.RenovateResultStatus = new("Disabled")
				case "disabled-closed-onboarding":
					result.RenovateResultStatus = new("Onboarding Closed")
				case "disabled-no-config":
					result.RenovateResultStatus = new("No Config")
				case "onboarding":
					// Renovate reports this result since renovatebot/renovate#45531 (Aug 2026);
					// before that an onboarding run had no result and only status "onboarding",
					// handled below. Both mean the same, so both store "Onboarding".
					result.RenovateResultStatus = new("Onboarding")
				default:
					if finished.Result == "" {
						switch finished.Status {
						case "onboarding":
							result.RenovateResultStatus = new("Onboarding")
						default:
							result.RenovateResultStatus = new("Unknown")
						}
					} else {
						result.RenovateResultStatus = new(finished.Result)
					}
				}
			}

		case entry.Msg == "Creating PR":
			var pr prCreatingEntry
			if err := json.Unmarshal(data, &pr); err == nil && pr.Branch != "" {
				detail := getOrCreateDetail(branchMap, pr.Branch)
				detail.Action = api.PRActionCreated
				if pr.PRTitle != "" {
					detail.Title = pr.PRTitle
				} else if pr.Title != "" {
					detail.Title = pr.Title
				}
			}

		case strings.Contains(entry.Msg, "does not need updating"):
			if matches := prNumberRegex.FindStringSubmatch(entry.Msg); len(matches) == 2 {
				if num, err := strconv.Atoi(matches[1]); err == nil {
					var unch prUnchangedEntry
					if err := json.Unmarshal(data, &unch); err == nil && unch.Branch != "" {
						detail := getOrCreateDetail(branchMap, unch.Branch)
						detail.Action = api.PRActionUnchanged
						detail.Number = num
					}
				}
			}

		case entry.Msg == "git push":
			var gp gitPushEntry
			if err := json.Unmarshal(data, &gp); err == nil && gp.Branch != "" {
				for _, msg := range gp.Result.RemoteMessages.All {
					if matches := prURLRegex.FindStringSubmatch(msg); len(matches) == 2 {
						detail := getOrCreateDetail(branchMap, gp.Branch)
						if num, err := strconv.Atoi(matches[1]); err == nil {
							detail.Number = num
						}
						break
					}
				}
			}

		case entry.Msg == "PR created":
			var pc prResultEntry
			if err := json.Unmarshal(data, &pc); err == nil && pc.Branch != "" && pc.PR > 0 {
				detail := getOrCreateDetail(branchMap, pc.Branch)
				detail.Number = pc.PR
				detail.Action = api.PRActionCreated
				if detail.Title == "" && pc.PRTitle != "" {
					detail.Title = pc.PRTitle
				}
			}

		case entry.Msg == "PR updated":
			var pu prResultEntry
			if err := json.Unmarshal(data, &pu); err == nil && pu.Branch != "" && pu.PR > 0 {
				detail := getOrCreateDetail(branchMap, pu.Branch)
				detail.Number = pu.PR
				detail.Action = api.PRActionUpdated
				if pu.PRTitle != "" {
					detail.Title = pu.PRTitle
				}
			}

		case entry.Msg == "PR automerged":
			var pc prResultEntry
			if err := json.Unmarshal(data, &pc); err == nil && pc.Branch != "" {
				detail := getOrCreateDetail(branchMap, pc.Branch)
				detail.Action = api.PRActionAutomerged
				if pc.PR > 0 {
					detail.Number = pc.PR
				}
				if detail.Title == "" && pc.PRTitle != "" {
					detail.Title = pc.PRTitle
				}
			}

		case entry.Msg == "branches info extended":
			var bi branchesInfoEntry
			if err := json.Unmarshal(data, &bi); err == nil {
				for _, b := range bi.BranchesInfo {
					applyBranchSummary(branchMap, b, isActiveBranchResult(b.Result, b.PRNo))
				}
			}

		case entry.Msg == reportMsg:
			if rpt != nil {
				for _, repo := range rpt.Report.Repositories {
					for _, b := range repo.Branches {
						applyBranchSummary(branchMap, b, isActiveBranchResult(b.Result, b.PRNo))
					}
					for _, packageFiles := range repo.PackageFiles {
						hasReportedDeps = true
						for _, packageFile := range packageFiles {
							for _, dep := range packageFile.Deps {
								if dep.IsAbandoned {
									reportAbandoned[dep.Datasource+"/"+cmp.Or(dep.PackageName, dep.DepName)] = true
								}
							}
						}
					}
				}
			}
		}
	}

	// Build PRActivity and LogIssues if we parsed any log lines
	if parsedAnyLine {
		// A "repository-changed" run aborted before branch processing: its report
		// carries an empty branch list that means "not evaluated", not "no PRs".
		// Leave PRActivity nil so consumers keep the last known values.
		if result.RenovateResultStatus == nil || *result.RenovateResultStatus != renovateResultRepositoryChanged {
			result.PRActivity = buildPRActivity(branchMap)
		}
		logIssues := &api.LogIssues{
			WarnCount:      warnCount,
			ErrorCount:     errorCount,
			CategoryCounts: categoryCounts,
			Issues:         issues,
			Truncated:      issuesTruncated,
		}
		if hasDebugLog {
			logIssues.HasConfigMigration = &hasConfigMigration
		}
		// Abandonment is known at any log level from the report's looked-up
		// dependencies, and at debug level from the statistics line, which Renovate
		// only logs when something is abandoned (so its absence means zero). Prefer
		// the statistics line over merging: it covers every base branch and names
		// packages as looked up, which packageRules overrides can make differ from
		// the report's names.
		if len(abandoned) == 0 {
			abandoned = reportAbandoned
		}
		if hasDebugLog || hasReportedDeps {
			logIssues.AbandonedCount = new(len(abandoned))
			logIssues.AbandonedDependencies = sortedCapped(abandoned, MaxAbandonedDependencies)
		}
		result.LogIssues = logIssues
	}

	return result
}

// collectAbandoned adds "datasource/package" for every package in an
// "Abandoned package statistics" line. Bunyan merges the report into the top
// level of the log object, so datasources are the fields whose value is an
// object of strings; metadata fields (name, time, logContext, ...) are scalars.
func collectAbandoned(line []byte, into map[string]bool) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(line, &fields); err != nil {
		return
	}
	for datasource, raw := range fields {
		var pkgs map[string]string
		if json.Unmarshal(raw, &pkgs) != nil {
			continue
		}
		for pkg := range pkgs {
			into[datasource+"/"+pkg] = true
		}
	}
}

// sortedCapped returns the set's keys sorted, capped at limit; nil when empty.
func sortedCapped(set map[string]bool, limit int) []string {
	if len(set) == 0 {
		return nil
	}
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) > limit {
		keys = keys[:limit]
	}
	return keys
}

// isActiveBranchResult reports whether a branch from a summary source
// (branches info extended or Printing report) should be tracked as a PR.
// Returns false for stale, not-scheduled, and planned-but-not-executed branches.
func isActiveBranchResult(result string, prNo *int) bool {
	if result == "" {
		// Planned-but-not-executed (e.g. onboarding repos, concurrency limit):
		// only active if a real PR number is known.
		return prNo != nil && *prNo > 0
	}
	switch result {
	case "already-existed", "not-scheduled", "error", "pending", "no-work":
		return false
	case "pr-edited":
		// The branch was modified by someone other than Renovate, so Renovate
		// skipped it. Without a PR number there is no open PR (e.g. "Branch has
		// been edited but found no PR - skipping").
		return prNo != nil && *prNo > 0
	}
	return true
}

// applyBranchSummary applies a branch summary item to branchMap.
// If the branch is already in the map, it backfills title and PR number.
// If it is new and active is true, a new entry is created with the mapped action.
func applyBranchSummary(branchMap map[string]*api.PRDetail, b branchSummaryItem, active bool) {
	if b.BranchName == "" {
		return
	}
	if existing, ok := branchMap[b.BranchName]; ok {
		if existing.Title == "" && b.PRTitle != "" {
			existing.Title = b.PRTitle
		}
		if existing.Number == 0 && b.PRNo != nil && *b.PRNo > 0 {
			existing.Number = *b.PRNo
		}
		return
	}
	if !active {
		return
	}
	detail := getOrCreateDetail(branchMap, b.BranchName)
	detail.Action = branchResultToAction(b.Result)
	detail.Title = b.PRTitle
	if b.PRNo != nil && *b.PRNo > 0 {
		detail.Number = *b.PRNo
	}
}

// branchResultToAction maps a Renovate branch result string to a PRAction.
// Unknown or empty results default to PRActionUnchanged. "pr-edited" means the PR
// was edited by a user and Renovate left it alone, so it is unchanged too; actual
// Renovate updates are detected via the per-message "PR updated" log line.
func branchResultToAction(result string) api.PRAction {
	switch result {
	case "needs-approval":
		return api.PRActionNeedsApproval
	case "automerged":
		return api.PRActionAutomerged
	case "pr-created":
		return api.PRActionCreated
	default:
		return api.PRActionUnchanged
	}
}

// getOrCreateDetail returns the PRDetail for a branch, creating it if needed.
func getOrCreateDetail(m map[string]*api.PRDetail, branch string) *api.PRDetail {
	if d, ok := m[branch]; ok {
		return d
	}
	d := &api.PRDetail{Branch: branch}
	m[branch] = d
	return d
}

// buildPRActivity collapses the branch map into counts and a capped PRDetail slice.
func buildPRActivity(branchMap map[string]*api.PRDetail) *api.PRActivity {
	activity := &api.PRActivity{}

	if len(branchMap) == 0 {
		return activity
	}

	// Default action for branches that only appeared in "git push" or "PR created" messages
	for _, detail := range branchMap {
		if detail.Action == "" && detail.Number > 0 {
			detail.Action = api.PRActionUpdated
		}
	}

	// Count actions across all branches (before truncation)
	for _, detail := range branchMap {
		switch detail.Action {
		case api.PRActionAutomerged:
			activity.Automerged++
		case api.PRActionCreated:
			activity.Created++
		case api.PRActionUpdated:
			activity.Updated++
		case api.PRActionNeedsApproval:
			activity.NeedsApproval++
		case api.PRActionUnchanged:
			activity.Unchanged++
		}
	}

	// Collect all PRDetails, sorted by action priority (automerged > created > updated > unchanged), then branch name
	prs := make([]api.PRDetail, 0, len(branchMap))
	for _, detail := range branchMap {
		prs = append(prs, *detail)
	}
	sort.Slice(prs, func(i, j int) bool {
		oi, oj := actionOrder[prs[i].Action], actionOrder[prs[j].Action]
		if oi != oj {
			return oi < oj
		}
		return prs[i].Branch < prs[j].Branch
	})

	// Cap at MaxPRDetails
	if len(prs) > MaxPRDetails {
		prs = prs[:MaxPRDetails]
		activity.Truncated = true
	}

	activity.PRs = prs
	return activity
}
