package usecase

import (
	"adserver/internal/domain"
	"testing"
)

func TestAuctionService_Run(t *testing.T) {
	service := NewAuctionService()

	tests := []struct {
		name      string
		campaigns []*domain.Campaign
		wantID    int
		wantNil   bool
	}{
		{
			name: "Select highest price",
			campaigns: []*domain.Campaign{
				{ID: 1, Price: 1.5},
				{ID: 2, Price: 2.5},
				{ID: 3, Price: 2.0},
			},
			wantID: 2,
		},
		{
			name:      "Empty list returns nil",
			campaigns: []*domain.Campaign{},
			wantNil:   true,
		},
		{
			name: "All same price, returns first one",
			campaigns: []*domain.Campaign{
				{ID: 1, Price: 1.0},
				{ID: 2, Price: 1.0},
			},
			wantID: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.Run(tt.campaigns)
			if tt.wantNil {
				if got != nil {
					t.Errorf("got %v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatalf("got nil, want ID %d", tt.wantID)
			}
			if got.ID != tt.wantID {
				t.Errorf("got ID %d, want %d", got.ID, tt.wantID)
			}
		})
	}
}
