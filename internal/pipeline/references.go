package pipeline

import (
	"net/url"
	"sort"
	"strings"
)

// CleanReferences normalizes a finding's References list: it trims whitespace,
// drops blanks and duplicates, keeps only syntactically valid http(s) URLs, and
// returns them sorted for deterministic report output. A reference that is not a
// valid absolute http(s) URL is dropped — references in a report should be
// clickable, not free text. The input slice is not modified.
func CleanReferences(refs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range refs {
		u := strings.TrimSpace(r)
		if u == "" || !validRefURL(u) {
			continue
		}
		if seen[u] {
			continue
		}
		seen[u] = true
		out = append(out, u)
	}
	sort.Strings(out)
	return out
}

// CleanFindingReferences applies CleanReferences in place to every finding and
// returns the total number of references removed (blank, duplicate or invalid).
func CleanFindingReferences(findings []ReportFinding) int {
	removed := 0
	for i := range findings {
		before := len(findings[i].References)
		findings[i].References = CleanReferences(findings[i].References)
		removed += before - len(findings[i].References)
	}
	return removed
}

// validRefURL reports whether s is an absolute http(s) URL with a host.
func validRefURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.Host != ""
}
