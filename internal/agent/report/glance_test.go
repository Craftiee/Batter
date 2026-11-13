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
