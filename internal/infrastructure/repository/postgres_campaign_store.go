package repository

import (
	"adserver/internal/domain"
	"log/slog"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// PostgresCampaignRepository implements domain.CampaignRepository for PostgreSQL.
type PostgresCampaignRepository struct {
	db *sqlx.DB
}

// NewPostgresCampaignRepository creates a new instance of the repository.
func NewPostgresCampaignRepository(db *sqlx.DB) *PostgresCampaignRepository {
	return &PostgresCampaignRepository{db: db}
}

// Add inserts a new campaign into the database.
func (r *PostgresCampaignRepository) Add(c *domain.Campaign) {
	query := `
		INSERT INTO campaigns (click_url, price, clicks, target_countries, target_browsers)
		VALUES (:click_url, :price, :clicks, :target_countries, :target_browsers)
	`
	// Map domain model to a temporary struct for SQLX named execution
	arg := map[string]interface{}{
		"click_url":        c.ClickURL,
		"price":            c.Price,
		"clicks":           c.Clicks,
		"target_countries": pq.StringArray(c.Targeting.Countries),
		"target_browsers":  pq.StringArray(c.Targeting.Browsers),
	}

	_, err := r.db.NamedExec(query, arg)
	if err != nil {
		slog.Error("Failed to add campaign to Postgres", "error", err, "campaign_id", c.ID)
	}
}

// GetAll retrieves all campaigns from the database.
func (r *PostgresCampaignRepository) GetAll() []*domain.Campaign {
	var results []struct {
		ID              int            `db:"id"`
		ClickURL        string         `db:"click_url"`
		Price           float64        `db:"price"`
		Clicks          int            `db:"clicks"`
		TargetCountries pq.StringArray `db:"target_countries"`
		TargetBrowsers  pq.StringArray `db:"target_browsers"`
	}

	query := "SELECT id, click_url, price, clicks, target_countries, target_browsers FROM campaigns"
	err := r.db.Select(&results, query)
	if err != nil {
		slog.Error("Failed to fetch campaigns from Postgres", "error", err)
		return nil
	}

	campaigns := make([]*domain.Campaign, len(results))
	for i, res := range results {
		campaigns[i] = &domain.Campaign{
			ID:       res.ID,
			ClickURL: res.ClickURL,
			Price:    res.Price,
			Clicks:   res.Clicks,
			Targeting: domain.Targeting{
				Countries: []string(res.TargetCountries),
				Browsers:  []string(res.TargetBrowsers),
			},
		}
	}

	return campaigns
}

// IncrementClicks atomically increments the click counter for a campaign.
func (r *PostgresCampaignRepository) IncrementClicks(id int) {
	r.IncrementClicksBy(id, 1)
}

// IncrementClicksBy increments the click counter by a specific delta.
func (r *PostgresCampaignRepository) IncrementClicksBy(id int, delta int) {
	query := "UPDATE campaigns SET clicks = clicks + $1, updated_at = NOW() WHERE id = $2"
	_, err := r.db.Exec(query, delta, id)
	if err != nil {
		slog.Error("Failed to increment clicks in Postgres", "error", err, "campaign_id", id, "delta", delta)
	}
}

// Delete removes a campaign from the database by its ID.
func (r *PostgresCampaignRepository) Delete(id int) error {
	query := "DELETE FROM campaigns WHERE id = $1"
	_, err := r.db.Exec(query, id)
	if err != nil {
		slog.Error("Failed to delete campaign from Postgres", "error", err, "campaign_id", id)
		return err
	}
	return nil
}
