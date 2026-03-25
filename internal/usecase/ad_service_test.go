package usecase

import (
	"adserver/internal/domain"
	"adserver/internal/mocks"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
)

func TestAdService_SelectAd_WithMocks(t *testing.T) {
	campaigns := []*domain.Campaign{
		{
			ID:    1,
			Price: 1.0,
			Targeting: domain.Targeting{
				Countries: []string{"US"},
				Browsers:  []string{"Chrome"},
			},
		},
		{
			ID:    2,
			Price: 2.0,
			Targeting: domain.Targeting{
				Countries: []string{"US"},
				Browsers:  []string{"Chrome"},
			},
		},
	}

	targeting := NewTargetingService()
	auction := NewAuctionService()
	metrics := NewBusinessMetrics()

	t.Run("Selects best matching campaign", func(t *testing.T) {
		repo := mocks.NewMockCampaignRepository(t)
		geo := mocks.NewMockGeoIPService(t)
		ua := mocks.NewMockUAParser(t)
		clickStore := new(mocks.MockClickStore)

		service := NewAdService(repo, clickStore, targeting, auction, geo, ua, metrics)

		repo.On("GetAll").Return(campaigns)
		geo.On("GetCountryByIP", "1.2.3.4").Return("US")
		ua.On("ParseBrowser", "Mozilla/5.0...").Return("Chrome")
		clickStore.On("Increment", mock.Anything, 2).Return(nil)

		winner := service.SelectAd("1.2.3.4", "Mozilla/5.0...", "", "")

		if winner == nil || winner.ID != 2 {
			t.Errorf("expected ID 2, got %v", winner)
		}
		
		// Wait for goroutine
		time.Sleep(10 * time.Millisecond)
		
		repo.AssertExpectations(t)
		geo.AssertExpectations(t)
		ua.AssertExpectations(t)
		clickStore.AssertExpectations(t)
	})

	t.Run("Returns nil when no match", func(t *testing.T) {
		repo := mocks.NewMockCampaignRepository(t)
		geo := mocks.NewMockGeoIPService(t)
		ua := mocks.NewMockUAParser(t)
		clickStore := new(mocks.MockClickStore)

		service := NewAdService(repo, clickStore, targeting, auction, geo, ua, metrics)

		repo.On("GetAll").Return(campaigns)
		geo.On("GetCountryByIP", "1.2.3.4").Return("UA")
		ua.On("ParseBrowser", "Mozilla/5.0...").Return("Chrome")

		winner := service.SelectAd("1.2.3.4", "Mozilla/5.0...", "", "")

		if winner != nil {
			t.Errorf("expected nil, got %v", winner)
		}
	})

	t.Run("Override works", func(t *testing.T) {
		repo := mocks.NewMockCampaignRepository(t)
		geo := mocks.NewMockGeoIPService(t)
		ua := mocks.NewMockUAParser(t)
		clickStore := new(mocks.MockClickStore)

		service := NewAdService(repo, clickStore, targeting, auction, geo, ua, metrics)

		repo.On("GetAll").Return(campaigns)
		clickStore.On("Increment", mock.Anything, 2).Return(nil)

		// geo and ua shouldn't be called because of overrides
		winner := service.SelectAd("1.2.3.4", "Mozilla/5.0...", "US", "Chrome")

		if winner == nil || winner.ID != 2 {
			t.Errorf("expected ID 2, got %v", winner)
		}

		// Wait for goroutine
		time.Sleep(10 * time.Millisecond)
		repo.AssertExpectations(t)
		clickStore.AssertExpectations(t)
	})
}
