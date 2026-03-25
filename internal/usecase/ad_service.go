package usecase

import (
	"adserver/internal/domain"
	"context"
	"fmt"
	"log/slog"
)

// ClickStore defines the interface for fast click tracking.
type ClickStore interface {
	Increment(ctx context.Context, campaignID int) error
}

// AdService orchestrates the ad selection process.
type AdService struct {
	repo       domain.CampaignRepository
	clickStore ClickStore
	targeting  *TargetingService
	auction    *AuctionService
	geo        domain.GeoIPService
	ua         domain.UAParser
	metrics    *BusinessMetrics
}

func NewAdService(
	repo domain.CampaignRepository,
	clickStore ClickStore,
	targeting *TargetingService,
	auction *AuctionService,
	geo domain.GeoIPService,
	ua domain.UAParser,
	metrics *BusinessMetrics,
) *AdService {
	return &AdService{
		repo:       repo,
		clickStore: clickStore,
		targeting:  targeting,
		auction:    auction,
		geo:        geo,
		ua:         ua,
		metrics:    metrics,
	}
}

// SelectAd processes a request and returns the winning campaign.
func (s *AdService) SelectAd(ip, userAgent, countryOverride, browserOverride string) *domain.Campaign {
	country := countryOverride
	if country == "" {
		country = s.geo.GetCountryByIP(ip)
	}

	browser := browserOverride
	if browser == "" {
		browser = s.ua.ParseBrowser(userAgent)
	}

	user := &domain.User{
		IP:      ip,
		Country: country,
		Browser: browser,
	}

	slog.Debug("Processing ad selection", "ip", ip, "country", country, "browser", browser)

	campaigns := s.repo.GetAll()
	matched := s.targeting.FilterCampaigns(campaigns, user)
	
	// Finalize business metrics
	if len(matched) > 0 {
		s.metrics.CampaignsMatched.Add(float64(len(matched)))
	}

	winner := s.auction.Run(matched)

	if winner != nil {
		slog.Info("Campaign selected", "id", winner.ID, "price", winner.Price, "country", country)
		
		// Track auction victory in Prometheus
		s.metrics.AuctionsWon.WithLabelValues(fmt.Sprintf("%d", winner.ID)).Inc()

		// Track click in fast store (Redis)
		go func(id int) {
			if err := s.clickStore.Increment(context.Background(), id); err != nil {
				slog.Error("Failed to track click in store", "error", err, "campaign_id", id)
			}
		}(winner.ID)
	}

	return winner
}

// GetStats returns all campaigns for statistics.
func (s *AdService) GetStats() []*domain.Campaign {
	return s.repo.GetAll()
}

// CreateCampaign adds a new campaign to the system.
func (s *AdService) CreateCampaign(c *domain.Campaign) {
	s.repo.Add(c)
}

// DeleteCampaign removes a campaign from the system.
func (s *AdService) DeleteCampaign(id int) error {
	return s.repo.Delete(id)
}
