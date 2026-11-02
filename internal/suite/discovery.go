// Package suite adapts Armur-suite contract records (github.com/Armur-Ai/
// armur-contracts) into Pentest Swarm's internal types, so evidence produced by
// the other products (Hayagriva discovery, Akira actions/paths, ...) can be
// consumed through the existing seams without coupling the swarm core to any
// peer's implementation.
//
// This is the P1 consumption seam: a Hayagriva DiscoveryBundle becomes a
// ctxpack.Pack, which SeedImported already warm-starts onto the blackboard —
// the same path as `--context`. The in-tree ReconAgent remains as a fallback
// until Hayagriva reaches parity; nothing here removes it.
package suite

import (
	"fmt"
	"strings"

	"github.com/Armur-Ai/Pentest-Swarm-AI/internal/ctxpack"
	contracts "github.com/Armur-Ai/armur-contracts"
)

// DiscoveryBundleToPack converts a contracts.DiscoveryBundle into the
// ctxpack.Pack the swarm already knows how to seed. Endpoints/hosts/services
// become Pack endpoints; technologies + coverage gaps go into the brief.
// Discovery emits no findings (scanner claims are not confirmed findings), so
// Pack.Findings stays empty.
func DiscoveryBundleToPack(b contracts.DiscoveryBundle) *ctxpack.Pack {
	p := &ctxpack.Pack{}
	seen := map[string]bool{}
	var techs []string
	for _, o := range b.Components {
		switch o.Kind {
		case "endpoint", "host", "service":
			if o.Value != "" && !seen[o.Value] {
				seen[o.Value] = true
				p.Endpoints = append(p.Endpoints, o.Value)
			}
		case "technology":
			techs = append(techs, o.Value)
		}
	}
	for _, c := range b.Collectors {
		p.Sources = append(p.Sources, c.Name)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Imported discovery from Hayagriva (bundle %s): %d endpoints/hosts/services",
		b.BundleID, len(p.Endpoints))
	if len(techs) > 0 {
		fmt.Fprintf(&sb, "; technologies: %s", strings.Join(dedup(techs), ", "))
	}
	for _, lim := range b.Limits {
		fmt.Fprintf(&sb, "\n(coverage gap: %s)", lim)
	}
	p.Brief = sb.String()
	return p
}

// EnvelopeToPack decodes a DiscoveryBundle envelope and converts it. It returns
// an error for a non-DiscoveryBundle kind rather than guessing.
func EnvelopeToPack(env contracts.Envelope) (*ctxpack.Pack, error) {
	if env.Kind != "DiscoveryBundle" {
		return nil, fmt.Errorf("suite: expected DiscoveryBundle envelope, got %q", env.Kind)
	}
	var b contracts.DiscoveryBundle
	if err := env.Decode(&b); err != nil {
		return nil, fmt.Errorf("suite: decode DiscoveryBundle: %w", err)
	}
	return DiscoveryBundleToPack(b), nil
}

func dedup(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
