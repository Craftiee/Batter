// Package store is a self-contained persistence layer for campaigns, their
// reports, and the weakness lifecycle (open -> closed) across re-runs. It is
// deliberately decoupled from the swarm engine: it depends only on the pure
// pipeline types and a pure-Go SQLite driver, so it can be built and tested in
// isolation and wired into a run path later (UI-1.3/UI-1.4).
package store

import (
	"context"
	"errors"

	"github.com/Armur-Ai/Pentest-Swarm-AI/internal/pipeline"
	"github.com/google/uuid"
)

// ErrNotFound is returned when a requested campaign or report does not exist.
var ErrNotFound = errors.New("store: not found")

// CampaignStore persists campaigns and their reports. Implementations must be
// safe for sequential use; a SQLite-backed implementation is provided by Open.
type CampaignStore interface {
	// SaveCampaign inserts or updates a campaign by its ID.
	SaveCampaign(ctx context.Context, c pipeline.Campaign) error
	// GetCampaign returns a campaign by ID, or ErrNotFound.
	GetCampaign(ctx context.Context, id uuid.UUID) (pipeline.Campaign, error)

	// SaveReport inserts or replaces the stored report for a campaign.
	SaveReport(ctx context.Context, campaignID uuid.UUID, rep *pipeline.PentestReport) error
	// GetReport returns the stored report for a campaign, or ErrNotFound.
	GetReport(ctx context.Context, campaignID uuid.UUID) (*pipeline.PentestReport, error)

	// Close releases the underlying database handle.
	Close() error
}
