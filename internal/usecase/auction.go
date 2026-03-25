package usecase

import "adserver/internal/domain"

// AuctionService defines the logic for selecting the best campaign.
type AuctionService struct{}

func NewAuctionService() *AuctionService {
	return &AuctionService{}
}

// Run selects the campaign with the highest price from the provided list.
func (s *AuctionService) Run(campaigns []*domain.Campaign) *domain.Campaign {
	if len(campaigns) == 0 {
		return nil
	}

	var winner *domain.Campaign
	maxPrice := -1.0

	for _, c := range campaigns {
		if c.Price > maxPrice {
			maxPrice = c.Price
			winner = c
		}
	}

	return winner
}
