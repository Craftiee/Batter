package oracle

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Armur-Ai/Pentest-Swarm-AI/internal/pipeline"
	"github.com/Armur-Ai/Pentest-Swarm-AI/internal/swarm/blackboard"
	"github.com/Armur-Ai/Pentest-Swarm-AI/internal/swarm/verify"
)

// economyModel is a cheap-tier model string: its judgments are not auto-trusted,
// so a high-stakes candidate reaches the oracle stage (mirrors verify's tests).
const economyModel = "deepseek/deepseek-v4.1-flash"

// Full live path: BuildLive → Corroborator → a differential oracle probes a real
// (httptest) server → the boundary-crossing finding is PROVEN and promoted, with
// the oracle receipt attached. This is the end-to-end proof that --verify works.
func TestEndToEnd_LiveDifferentialProvesViaCorroborator(t *testing.T) {
	// An IDOR: id=2 (another user) returns data; anything else is forbidden.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("id") == "2" {
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"user":"victim","card":"4111-1111-1111-1111"}`))
			return
		}
		w.WriteHeader(403)
		_, _ = w.Write([]byte(`{"error":"forbidden"}`))
	}))
	defer srv.Close()

	spec, err := verify.NewDifferentialSpec(
		"GET /api/user?id="+verify.DefaultMarker+" HTTP/1.1\r\nHost: placeholder\r\n\r\n",
		"", "2", "999999", "victim",
	)
	if err != nil {
		t.Fatal(err)
	}

	// No OOB session; a real HTTP client drives the differential + timing oracles.
	oracles := BuildLive(nil, srv.Client(), Options{})
	corr := verify.New(verify.Policy{MaxOracleProbes: 5}, nil).WithOracles(oracles...)

	cand := verify.Candidate{
		Target:    srv.URL,
		Type:      blackboard.TypeCVEMatch,
		Severity:  pipeline.SeverityCritical, // high-stakes → reaches the oracle stage
		Detail:    "possible IDOR on /api/user/{id}",
		Model:     economyModel,
		Pheromone: 0.4,
		Spec:      spec,
	}

	dec, w, proof := corr.DecideWithProof(context.Background(), cand, nil)
	if dec != verify.Promote {
		t.Fatalf("decision = %v, want Promote (proven IDOR)", dec)
	}
	if !proof.Proven() || proof.Oracle != "differential-response" {
		t.Fatalf("proof = %+v, want proven via differential-response", proof)
	}
	if w < 0.95 {
		t.Errorf("proven weight = %.2f, want >= 0.95", w)
	}
	if corr.OracleProbes() == 0 {
		t.Error("an oracle probe should have been spent")
	}
}

// A finding WITHOUT a recipe falls through the live oracles untouched (they are
// all spec-gated) — no probe is spent, nothing is proven.
func TestEndToEnd_NoSpecNoLiveProbe(t *testing.T) {
	oracles := BuildLive(nil, http.DefaultClient, Options{})
	corr := verify.New(verify.Policy{MaxOracleProbes: 5}, nil).WithOracles(oracles...)

	cand := verify.Candidate{
		Target:    "http://unreachable.invalid",
		Type:      blackboard.TypePotentialSQLI,
		Severity:  pipeline.SeverityCritical,
		Detail:    "blind sqli",
		Model:     economyModel,
		Pheromone: 0.4,
		// no Spec
	}
	dec, _, proof := corr.DecideWithProof(context.Background(), cand, nil)
	if dec != verify.Pass {
		t.Errorf("decision = %v, want Pass (no recipe, no verifier)", dec)
	}
	if proof.Proven() {
		t.Error("nothing should be proven without a recipe")
	}
	if corr.OracleProbes() != 0 {
		t.Errorf("no probe should be spent without a recipe, got %d", corr.OracleProbes())
	}
}
