package usecase

import (
	"adserver/internal/domain"
	"context"
	"log/slog"
	"time"
)

// ClickTracker defines the interface for tracking clicks in a fast way (Redis).
type ClickTracker interface {
	FlushAll(ctx context.Context) (map[int]int, error)
}

// ClickSyncWorker handles periodic synchronization of click counters from Redis to Postgres.
type ClickSyncWorker struct {
	tracker   ClickTracker
	repo      domain.CampaignRepository
	interval  time.Duration
}

// NewClickSyncWorker creates a new instance of the worker.
func NewClickSyncWorker(tracker ClickTracker, repo domain.CampaignRepository, interval time.Duration) *ClickSyncWorker {
	return &ClickSyncWorker{
		tracker:  tracker,
		repo:     repo,
		interval: interval,
	}
}

// Start runs the sync loop in a background goroutine.
func (w *ClickSyncWorker) Start(ctx context.Context) {
	slog.Info("Click Sync Worker started", "interval", w.interval)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.sync(ctx)
		case <-ctx.Done():
			slog.Info("Click Sync Worker stopping, performing final sync...")
			// Use a short-lived background context for the final sync
			finalCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			w.sync(finalCtx)
			cancel()
			return
		}
	}
}

func (w *ClickSyncWorker) sync(ctx context.Context) {
	clicks, err := w.tracker.FlushAll(ctx)
	if err != nil {
		slog.Error("Failed to flush clicks from Redis", "error", err)
		return
	}

	if len(clicks) == 0 {
		return
	}

	slog.Debug("Syncing clicks to database", "campaigns_impacted", len(clicks))

	for campaignID, count := range clicks {
		// Update Postgres with the delta
		// Note: We should probably add IncrementClicksBy(id, delta) to the interface 
		// to avoid multiple SQL calls. Let's do that for better performance.
		w.repo.IncrementClicksBy(campaignID, count)
	}
}
