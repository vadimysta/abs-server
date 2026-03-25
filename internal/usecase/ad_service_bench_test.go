package usecase

import (
	"adserver/internal/domain"
	"adserver/internal/mocks"
	"context"
	"fmt"
	"testing"
	// "github.com/stretchr/testify/mock"
)

// NoOpClickStore is a dummy click store for benchmarks.
type NoOpClickStore struct{}

func (s *NoOpClickStore) Increment(ctx context.Context, id int) error { return nil }

func BenchmarkAdService_SelectAd(b *testing.B) {
	targeting := NewTargetingService()
	auction := NewAuctionService()
	metrics := NewBusinessMetrics()
	clickStore := &NoOpClickStore{}

	scenarios := []int{10, 100, 1000}

	for _, count := range scenarios {
		b.Run(fmt.Sprintf("Campaigns-%d", count), func(b *testing.B) {
			repo := mocks.NewMockCampaignRepository(b)
			geo := mocks.NewMockGeoIPService(b)
			ua := mocks.NewMockUAParser(b)

			campaigns := make([]*domain.Campaign, count)
			for i := 0; i < count; i++ {
				campaigns[i] = &domain.Campaign{
					ID:    i,
					Price: float64(i),
					Targeting: domain.Targeting{
						Countries: []string{"US"},
						Browsers:  []string{"Chrome"},
					},
				}
			}

			repo.On("GetAll").Return(campaigns).Maybe()
			geo.On("GetCountryByIP", "1.2.3.4").Return("US").Maybe()
			ua.On("ParseBrowser", "Mozilla/5.0...").Return("Chrome").Maybe()

			service := NewAdService(repo, clickStore, targeting, auction, geo, ua, metrics)

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				service.SelectAd("1.2.3.4", "Mozilla/5.0...", "", "")
			}
		})
	}
}
