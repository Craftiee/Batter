package oracle

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Armur-Ai/Pentest-Swarm-AI/internal/swarm/blackboard"
	"github.com/Armur-Ai/Pentest-Swarm-AI/internal/swarm/verify"
)

// scriptProbe returns baseline latencies (for delay==0) and attack latencies
// (for delay>0), consumed in order per mode.
func scriptProbe(baseline, attack []time.Duration, err error) TimeProbe {
	bi, ai := 0, 0
	return func(_ context.Context, _ verify.Candidate, delay time.Duration) (time.Duration, error) {
		if err != nil {
			return 0, err
		}
		if delay == 0 {
			d := baseline[bi%len(baseline)]
			bi++
			return d, nil
		}
		d := attack[ai%len(attack)]
		ai++
		return d, nil
	}
}

func sqliTimingCand() verify.Candidate {
	return verify.Candidate{Type: blackboard.TypePotentialSQLI, Detail: "time-based blind?"}
}

func fastCfg() TimingConfig {
	// Short injected delay keeps tests instant; probes return scripted values.
	return TimingConfig{Delay: 200 * time.Millisecond, BaselineSamples: 5, AttackSamples: 3}
}

func ms(v ...int) []time.Duration {
	out := make([]time.Duration, len(v))
	for i, x := range v {
		out[i] = time.Duration(x) * time.Millisecond
	}
	return out
}

func TestTiming_Applies(t *testing.T) {
	o := NewTiming(scriptProbe(ms(1), ms(1), nil))
	if !o.Applies(sqliTimingCand()) {
		t.Error("blind SQLi should apply")
	}
	if !o.Applies(verify.Candidate{Type: blackboard.TypeCVEMatch, Detail: "race condition window"}) {
		t.Error("race condition should apply by keyword")
	}
	if o.Applies(verify.Candidate{Type: blackboard.TypeMisconfig, Detail: "cors"}) {
		t.Error("unrelated finding should not apply")
	}
}

func TestTiming_NilProbeNeverApplies(t *testing.T) {
	if NewTiming(nil).Applies(sqliTimingCand()) {
		t.Error("nil-probe oracle must never apply")
	}
}

// A clean, consistent induced delay matching the payload = Proven.
func TestTiming_InducedDelayIsProven(t *testing.T) {
	// baseline ~20ms low jitter; attack ~ baseline + 200ms payload.
	o := NewTiming(
		scriptProbe(ms(18, 20, 22, 19, 21), ms(221, 219, 223), nil),
		WithTimingConfig(fastCfg()),
	)
	v, conf, proof, err := o.Probe(context.Background(), sqliTimingCand())
	if err != nil || v != verify.Proven {
		t.Fatalf("verdict=%v err=%v, want proven; proof=%q", v, err, proof)
	}
	if conf < 0.8 {
		t.Errorf("conf=%.2f too low", conf)
	}
}

// Attack latency indistinguishable from baseline = Disproven.
func TestTiming_NoEffectIsDisproven(t *testing.T) {
	o := NewTiming(
		scriptProbe(ms(18, 20, 22, 19, 21), ms(20, 19, 21), nil),
		WithTimingConfig(fastCfg()),
	)
	v, _, _, _ := o.Probe(context.Background(), sqliTimingCand())
	if v != verify.Disproven {
		t.Fatalf("verdict = %v, want disproven (no induced delay)", v)
	}
}

// A partial/inconsistent signal (one slow outlier, rest baseline) is
// Inconclusive, not a false Proven.
func TestTiming_InconsistentIsInconclusive(t *testing.T) {
	// One attack sample is slow, two are baseline → induced median ~baseline,
	// but above the noise floor region: lands in the ambiguous band.
	o := NewTiming(
		scriptProbe(ms(18, 20, 22, 19, 21), ms(260, 60, 65), nil),
		WithTimingConfig(TimingConfig{Delay: 200 * time.Millisecond, BaselineSamples: 5, AttackSamples: 3, SigmaK: 3, MinInducedFrac: 0.6}),
	)
	v, _, _, _ := o.Probe(context.Background(), sqliTimingCand())
	if v != verify.Inconclusive {
		t.Fatalf("verdict = %v, want inconclusive (inconsistent samples)", v)
	}
}

// A probe error surfaces (→ Inconclusive at the corroborator).
func TestTiming_ProbeErrorSurfaced(t *testing.T) {
	o := NewTiming(scriptProbe(nil, nil, errors.New("timeout")), WithTimingConfig(fastCfg()))
	_, _, _, err := o.Probe(context.Background(), sqliTimingCand())
	if err == nil {
		t.Fatal("want probe error surfaced")
	}
}

func TestTiming_ContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	o := NewTiming(scriptProbe(ms(20), ms(220), nil), WithTimingConfig(fastCfg()))
	if _, _, _, err := o.Probe(ctx, sqliTimingCand()); err == nil {
		t.Error("cancelled context should error")
	}
}

func TestTimingStats(t *testing.T) {
	if got := median(ms(10, 30, 20)); got != 20*time.Millisecond {
		t.Errorf("median = %v, want 20ms", got)
	}
	if got := median(ms(10, 20, 30, 40)); got != 25*time.Millisecond {
		t.Errorf("even median = %v, want 25ms", got)
	}
	if stddev(ms(20)) != 0 {
		t.Error("stddev of a single sample should be 0")
	}
	if stddev(ms(10, 10, 10)) != 0 {
		t.Error("stddev of constant samples should be 0")
	}
}

func TestTiming_ImplementsOracle(t *testing.T) {
	var _ verify.Oracle = NewTiming(scriptProbe(ms(1), ms(1), nil))
}
