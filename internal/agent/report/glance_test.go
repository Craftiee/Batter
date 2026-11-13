package report

import (
	"strings"
	"testing"

	"github.com/Armur-Ai/Pentest-Swarm-AI/internal/pipeline"
	"github.com/google/uuid"
)

func TestAtAGlance_HeadlineWithFixPlan(t *testing.T) {
	findings := []pipeline.ClassifiedFinding{
		{ID: uuid.New(), Title: "Deserialization RCE", AttackCategory: "rce", Severity: "critical", CVSSScore: 9, Confidence: "high", Verified: true},
		{ID: uuid.New(), Title: "BFLA to admin", AttackCategory: "privesc", Severity: "high", CVSSScore: 8, Confidence: "high"},
	}
	g := atAGlance(findings, "takeover")

	for _, want := range []string{"2 finding(s)", "1 critical, 1 high", "1 proven against the live target", "proven path(s) to the objective"} {
		if !strings.Contains(g, want) {
			t.Errorf("headline missing %q:\n%s", want, g)
		}
	}
}

func TestAtAGlance_EmptyForNoFindings(t *testing.T) {
	if g := atAGlance(nil, ""); g != "" {
		t.Errorf("no findings should yield an empty headline, got %q", g)
	}
}

func TestSummarizeChainCoverage_ProvenVsConsidered(t *testing.T) {
	provenFID := uuid.New()
	plan := &pipeline.AttackPlan{
		Paths: []pipeline.AttackPath{
			{Name: "SSRF→IMDS→cloud", ExpectedImpact: "cloud takeover", TargetFindingIDs: []uuid.UUID{provenFID},
				Steps: []pipeline.AttackStep{{TechniqueID: "T1552.005"}}},
			{Name: "BOLA enumeration", ExpectedImpact: "data exposure", TargetFindingIDs: []uuid.UUID{uuid.New()}},
		},
	}
	findings := []pipeline.ClassifiedFinding{{ID: provenFID, Verified: true}}
	cov := summarizeChainCoverage(plan, findings)

	if len(cov) != 3 { // header + 2 chains
		t.Fatalf("expected header + 2 rows, got %d: %v", len(cov), cov)
	}
	if !strings.Contains(cov[0], "2 chain(s)") || !strings.Contains(cov[0], "1 reached a proven finding") {
		t.Errorf("header wrong: %q", cov[0])
	}
	joined := strings.Join(cov, "\n")
	if !strings.Contains(joined, "SSRF→IMDS→cloud — **✅ proven**") {
		t.Errorf("proven chain not marked: %s", joined)
	}
	if !strings.Contains(joined, "BOLA enumeration — **considered**") {
		t.Errorf("considered chain not marked: %s", joined)
	}
}

func TestSummarizeChainCoverage_NilPlan(t *testing.T) {
	if got := summarizeChainCoverage(nil, nil); got != nil {
		t.Errorf("nil plan should yield nil, got %v", got)
	}
}
