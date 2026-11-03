package suite

import (
	"testing"

	"github.com/Armur-Ai/Pentest-Swarm-AI/internal/attackgraph"
	contracts "github.com/Armur-Ai/armur-contracts"
)

func TestSnapshotFromGraph(t *testing.T) {
	g := attackgraph.New()
	g.AddNode(attackgraph.Node{ID: "entry", Type: attackgraph.NodeEntry, Label: "Internet"})
	g.AddNode(attackgraph.Node{ID: "obj", Type: attackgraph.NodeObjective, Label: "PII"})
	g.AddEdge(attackgraph.Edge{From: "entry", To: "obj", Type: attackgraph.EdgeExploits, Exploitability: 1.0, Verified: true})

	snap := SnapshotFromGraph(g, "PII", "rev-1")
	if len(snap.Nodes) != 2 {
		t.Fatalf("nodes = %d, want 2", len(snap.Nodes))
	}
	if len(snap.Edges) != 1 || !snap.Edges[0].Verified || snap.Edges[0].Exploitability != 1.0 {
		t.Fatalf("edge mapping wrong: %+v", snap.Edges)
	}
	if snap.Revision != "rev-1" || snap.SnapshotID == "" {
		t.Fatalf("snapshot meta wrong: %+v", snap)
	}
}

func TestSnapshotEnvelopeRoundTrip(t *testing.T) {
	g := attackgraph.New()
	g.AddNode(attackgraph.Node{ID: "a", Type: attackgraph.NodeEntry, Label: "a"})
	env, err := SnapshotEnvelope(g, "", "rev-2", "v-test")
	if err != nil {
		t.Fatal(err)
	}
	if env.Kind != "AssessmentSnapshot" || env.Namespace != contracts.NSPentestSwarm {
		t.Fatalf("envelope meta wrong: %q %q", env.Kind, env.Namespace)
	}
	var got contracts.AssessmentSnapshot
	if err := env.Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Revision != "rev-2" || len(got.Nodes) != 1 {
		t.Fatalf("decoded snapshot wrong: %+v", got)
	}
}
