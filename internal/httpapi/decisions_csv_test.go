package httpapi

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Armur-Ai/Pentest-Swarm-AI/internal/store"
	"github.com/google/uuid"
)

func TestGetDecisionsCSV(t *testing.T) {
	var id uuid.UUID
	srv := newTestServer(t, func(ctx context.Context, s store.CampaignStore) { id = seedDecisions(ctx, s) })

	resp, err := http.Get(srv.URL + "/api/v1/campaigns/" + id.String() + "/decisions.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("content-type = %q want text/csv", ct)
	}
	b, _ := io.ReadAll(resp.Body)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 4 { // header + 3 decisions
		t.Fatalf("expected header + 3 rows, got %d:\n%s", len(lines), b)
	}
	if !strings.Contains(string(b), "agent") || !strings.Contains(string(b), "exploit") {
		t.Errorf("CSV missing expected content:\n%s", b)
	}
}

func TestGetDecisionsCSVEmptyHeaderOnly(t *testing.T) {
	srv := newTestServer(t, nil)
	resp, err := http.Get(srv.URL + "/api/v1/campaigns/" + uuid.New().String() + "/decisions.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d want 200", resp.StatusCode)
	}
	b, _ := io.ReadAll(resp.Body)
	if n := strings.Count(strings.TrimSpace(string(b)), "\n"); n != 0 {
		t.Errorf("unknown campaign should yield header-only CSV, got %d extra lines", n)
	}
}

func TestGetDecisionsCSVBadUUID(t *testing.T) {
	srv := newTestServer(t, nil)
	if status := getJSON(t, srv.URL+"/api/v1/campaigns/bad/decisions.csv", nil); status != http.StatusBadRequest {
		t.Errorf("bad UUID should be 400, got %d", status)
	}
}
