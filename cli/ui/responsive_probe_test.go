package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/Armur-Ai/Pentest-Swarm-AI/internal/pipeline"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// TestResponsiveNoOverflow drives the campaign model at a spread of window
// sizes (from a tiny pane up to a wide one), feeds it a stream of events, and
// asserts that no rendered line is wider than the window — i.e. the art/panels
// degrade instead of wrapping into noise — and that the viewport keeps at least
// a few rows and a scrollbar gutter renders.
func TestResponsiveNoOverflow(t *testing.T) {
	sizes := [][2]int{
		{24, 10}, {30, 14}, {40, 18}, {56, 24}, {72, 30}, {100, 40}, {160, 50},
	}
	for _, s := range sizes {
		w, h := s[0], s[1]
		var tm tea.Model = NewModel("live", "http://target.example/very/long/path/that/could/overflow", "find and prove everything")
		tm, _ = tm.Update(tea.WindowSizeMsg{Width: w, Height: h})
		// Stream a realistic burst of events so the log, findings and errors fill.
		for i := 0; i < 60; i++ {
			tm, _ = tm.Update(EventMsg(pipeline.CampaignEvent{
				EventType: pipeline.EventToolResult,
				AgentName: "recon",
				Detail:    strings.Repeat("nmap/httpx output segment ", 4),
				Timestamp: time.Now(),
			}))
		}
		tm, _ = tm.Update(EventMsg(pipeline.CampaignEvent{
			EventType: pipeline.EventError, AgentName: "exploit",
			Detail: "LLM provider returned 401 unauthorized — check your API key", Timestamp: time.Now(),
		}))
		// A chain with long reasoning + steps, so the chain panel is width-checked.
		tm, _ = tm.Update(EventMsg(pipeline.CampaignEvent{
			EventType: pipeline.EventChainStarted, AgentName: "exploit", Timestamp: time.Now(),
			Data: []byte(`{"id":"ch1","name":"BOLA to account takeover via leaked reset token","reasoning":"` +
				strings.Repeat("the recon surface exposed an IDOR on /vehicle/{id}/location which leaks owner email; ", 3) +
				`","steps":[{"name":"enumerate vehicle ids","technique":"T1595"},{"name":"leak owner email","technique":"T1213"},{"name":"reset password","technique":"T1110"}]}`),
		}))
		tm, _ = tm.Update(EventMsg(pipeline.CampaignEvent{
			EventType: pipeline.EventChainStep, AgentName: "exploit", Timestamp: time.Now(),
			Data: []byte(`{"chain_id":"ch1","step":"enumerate vehicle ids","success":true,"proof":"200 OK ids 1..50"}`),
		}))
		out := tm.(Model).View()
		for i, line := range strings.Split(out, "\n") {
			if lw := lipgloss.Width(line); lw > w {
				t.Errorf("size %dx%d: line %d width %d > window width %d: %q", w, h, i, lw, w, line)
			}
		}
		m := tm.(Model)
		if m.viewport.Height < 3 {
			t.Errorf("size %dx%d: viewport height %d < 3", w, h, m.viewport.Height)
		}
	}
}

// TestScrollingAndScrollbar verifies the event-log viewport scrolls on key
// input and that the scrollbar reflects position (thumb not pinned at bottom
// after scrolling up, and the column is exactly viewport.Height rows tall).
func TestScrollingAndScrollbar(t *testing.T) {
	var tm tea.Model = NewModel("live", "http://t", "obj")
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	for i := 0; i < 200; i++ {
		tm, _ = tm.Update(EventMsg(pipeline.CampaignEvent{
			EventType: pipeline.EventToolResult, AgentName: "recon",
			Detail: "line " + strings.Repeat("x", 10), Timestamp: time.Now(),
		}))
	}
	m := tm.(Model)
	if !m.viewport.AtBottom() {
		t.Fatalf("expected to follow tail (AtBottom) after streaming events")
	}
	bottomPct := m.viewport.ScrollPercent()
	// Scroll up a page.
	tm, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	m = tm.(Model)
	if m.viewport.ScrollPercent() >= bottomPct {
		t.Errorf("PgUp did not scroll up: before=%.2f after=%.2f", bottomPct, m.viewport.ScrollPercent())
	}
	// Scrollbar column must be exactly viewport.Height rows.
	sb := m.scrollbarCol()
	if got := strings.Count(sb, "\n") + 1; got != m.viewport.Height {
		t.Errorf("scrollbar rows = %d, want viewport height %d", got, m.viewport.Height)
	}
	if !strings.Contains(sb, "█") {
		t.Errorf("scrollbar has no thumb when content overflows")
	}
}

// TestChainPanelShowsReasoningAndSteps verifies the dedicated chain panel
// surfaces the planner's reasoning AND each step's live status — the feature
// that was previously generated and then dropped before reaching any screen.
func TestChainPanelShowsReasoningAndSteps(t *testing.T) {
	var tm tea.Model = NewModel("live", "http://t", "obj")
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 120, Height: 44})
	tm, _ = tm.Update(EventMsg(pipeline.CampaignEvent{
		EventType: pipeline.EventChainStarted, AgentName: "exploit", Timestamp: time.Now(),
		Data: []byte(`{"id":"ch1","name":"BOLA to ATO","reasoning":"chain the IDOR leak into a password reset",` +
			`"steps":[{"name":"enumerate ids","technique":"T1595"},{"name":"leak email","technique":"T1213"}]}`),
	}))
	tm, _ = tm.Update(EventMsg(pipeline.CampaignEvent{
		EventType: pipeline.EventChainStep, AgentName: "exploit", Timestamp: time.Now(),
		Data: []byte(`{"chain_id":"ch1","step":"enumerate ids","success":true,"proof":"ok"}`),
	}))
	tm, _ = tm.Update(EventMsg(pipeline.CampaignEvent{
		EventType: pipeline.EventChainStep, AgentName: "exploit", Timestamp: time.Now(),
		Data: []byte(`{"chain_id":"ch1","step":"leak email","success":false,"proof":"403"}`),
	}))

	m := tm.(Model)
	if len(m.chainList) != 1 {
		t.Fatalf("chainList = %d, want 1", len(m.chainList))
	}
	if got := []string{m.chainList[0].steps[0].status, m.chainList[0].steps[1].status}; got[0] != "ok" || got[1] != "fail" {
		t.Fatalf("step statuses = %v, want [ok fail]", got)
	}
	out := stripANSI(m.View())
	for _, want := range []string{"CHAINS", "BOLA to ATO", "chain the IDOR leak into a password reset", "T1595", "enumerate ids"} {
		if !strings.Contains(out, want) {
			t.Errorf("chain panel missing %q in:\n%s", want, out)
		}
	}
}
