package pipeline

import (
	"reflect"
	"testing"
)

func TestCleanReferences(t *testing.T) {
	in := []string{
		"https://cwe.mitre.org/data/definitions/89.html",
		"  https://owasp.org/Top10/A03_2021-Injection/  ", // trimmed
		"https://cwe.mitre.org/data/definitions/89.html",  // dup
		"",                 // blank
		"not a url",        // invalid
		"ftp://x.test/f",   // non-http scheme
		"https://",         // no host
		"javascript:alert", // no host
	}
	want := []string{
		"https://cwe.mitre.org/data/definitions/89.html",
		"https://owasp.org/Top10/A03_2021-Injection/",
	}
	got := CleanReferences(in)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("CleanReferences()=\n%#v\nwant\n%#v", got, want)
	}
}

func TestCleanReferencesEmpty(t *testing.T) {
	if got := CleanReferences(nil); got != nil {
		t.Errorf("nil input should yield nil, got %#v", got)
	}
	if got := CleanReferences([]string{"", "  "}); got != nil {
		t.Errorf("all-blank input should yield nil, got %#v", got)
	}
}

func TestCleanReferencesDoesNotMutateInput(t *testing.T) {
	in := []string{"https://b.test", "https://a.test", "bad"}
	_ = CleanReferences(in)
	if in[0] != "https://b.test" || in[2] != "bad" || len(in) != 3 {
		t.Errorf("input slice was mutated: %#v", in)
	}
}

func TestCleanFindingReferences(t *testing.T) {
	findings := []ReportFinding{
		{References: []string{"https://a.test", "https://a.test", "bad", ""}},
		{References: []string{"https://b.test"}},
	}
	removed := CleanFindingReferences(findings)
	if removed != 3 { // one dup, one invalid, one blank
		t.Fatalf("removed=%d want 3", removed)
	}
	if len(findings[0].References) != 1 || findings[0].References[0] != "https://a.test" {
		t.Errorf("finding 0 refs not cleaned: %#v", findings[0].References)
	}
	if len(findings[1].References) != 1 {
		t.Errorf("finding 1 refs changed unexpectedly: %#v", findings[1].References)
	}
}
