package suite

import (
	"fmt"
	"time"

	"github.com/Armur-Ai/Pentest-Swarm-AI/internal/attackgraph"
	contracts "github.com/Armur-Ai/armur-contracts"
)

// SnapshotFromGraph projects Pentest Swarm's attack graph into a
// contracts.AssessmentSnapshot — the shared wire form Akira/Engira consume.
// This is the P2 bridge: the authoritative graph still lives in Swarm today;
// this lets the suite read it through the common vocabulary without coupling to
// Swarm internals. Nothing in Swarm is removed.
func SnapshotFromGraph(g *attackgraph.Graph, objective, revision string) contracts.AssessmentSnapshot {
	snap := contracts.AssessmentSnapshot{
		SnapshotID: fmt.Sprintf("swarm-%d", time.Now().UnixNano()),
		Revision:   revision,
		TakenAt:    time.Now().UTC(),
	}
	for _, n := range g.AllNodes() {
		gn := contracts.GraphNode{ID: n.ID, Type: string(n.Type), Label: n.Label}
		if len(n.Meta) > 0 {
			gn.Meta = n.Meta
		}
		snap.Nodes = append(snap.Nodes, gn)
	}
	for _, e := range g.Edges() {
		snap.Edges = append(snap.Edges, contracts.GraphEdge{
			ID:             e.From + "->" + e.To,
			From:           e.From,
			To:             e.To,
			Kind:           string(e.Type),
			Exploitability: e.Exploitability,
			Verified:       e.Verified,
		})
	}
	if objective != "" {
		if entry, path, prob := g.BestPathToObjective(objective); len(path) > 0 {
			ap := contracts.AttackPath{Objective: objective, Probability: prob, Complete: true}
			_ = entry
			for _, e := range path {
				ap.Steps = append(ap.Steps, contracts.PathStep{
					EdgeID:   e.From + "->" + e.To,
					Verified: e.Verified,
				})
			}
			snap.Paths = append(snap.Paths, ap)
		}
	}
	return snap
}

// SnapshotEnvelope wraps a snapshot in a Swarm-attributed suite envelope.
func SnapshotEnvelope(g *attackgraph.Graph, objective, revision, version string) (contracts.Envelope, error) {
	return contracts.NewEnvelope(
		contracts.NSPentestSwarm,
		contracts.Producer{Product: "pentest-swarm", Version: version},
		"AssessmentSnapshot",
		SnapshotFromGraph(g, objective, revision),
	)
}
