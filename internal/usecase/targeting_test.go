package usecase

import (
	"adserver/internal/domain"
	"testing"
)

func TestTargetingService_FilterCampaigns(t *testing.T) {
	service := NewTargetingService()

	campaigns := []*domain.Campaign{
		{
			ID: 1,
			Targeting: domain.Targeting{
				Countries: []string{"US", "GB"},
				Browsers:  []string{"Chrome", "Firefox"},
			},
		},
		{
			ID: 2,
			Targeting: domain.Targeting{
				Countries: []string{"UA"},
				Browsers:  []string{"Safari"},
			},
		},
		{
			ID: 3,
			Targeting: domain.Targeting{
				Countries: []string{}, // All countries
				Browsers:  []string{}, // All browsers
			},
		},
	}

	tests := []struct {
		name     string
		user     *domain.User
		wantIDs  []int
	}{
		{
			name: "Match US Chrome",
			user: &domain.User{Country: "US", Browser: "Chrome"},
			wantIDs: []int{1, 3},
		},
		{
			name: "Match UA Safari",
			user: &domain.User{Country: "UA", Browser: "Safari"},
			wantIDs: []int{2, 3},
		},
		{
			name: "Match None specific, but match catch-all",
			user: &domain.User{Country: "FR", Browser: "Opera"},
			wantIDs: []int{3},
		},
		{
			name: "Match GB Firefox",
			user: &domain.User{Country: "GB", Browser: "Firefox"},
			wantIDs: []int{1, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.FilterCampaigns(campaigns, tt.user)
			if len(got) != len(tt.wantIDs) {
				t.Errorf("got %d campaigns, want %d", len(got), len(tt.wantIDs))
			}
			for i, c := range got {
				if c.ID != tt.wantIDs[i] {
					t.Errorf("got ID %d, want %d at index %d", c.ID, tt.wantIDs[i], i)
				}
			}
		})
	}
}
