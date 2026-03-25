package repository

import (
	"adserver/internal/domain"
	"sync"
)

// InMemCampaignRepository implements domain storage in memory.
type InMemCampaignRepository struct {
	mu        sync.RWMutex
	campaigns map[int]*domain.Campaign
}

func NewInMemCampaignRepository() *InMemCampaignRepository {
	return &InMemCampaignRepository{
		campaigns: make(map[int]*domain.Campaign),
	}
}

// Add inserts a new campaign or updates existing one.
func (s *InMemCampaignRepository) Add(c *domain.Campaign) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.campaigns[c.ID] = c
}

// IncrementClicks increases the click count for a specific campaign.
func (s *InMemCampaignRepository) IncrementClicks(id int) {
	s.IncrementClicksBy(id, 1)
}

// IncrementClicksBy increases the click count by a specific delta.
func (s *InMemCampaignRepository) IncrementClicksBy(id int, delta int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c, ok := s.campaigns[id]; ok {
		c.Clicks += delta
	}
}

// GetAll returns a snapshot of all campaigns.
// It returns a slice of COPIES to prevent data races.
func (s *InMemCampaignRepository) GetAll() []*domain.Campaign {
	s.mu.RLock()
	defer s.mu.RUnlock()

	res := make([]*domain.Campaign, 0, len(s.campaigns))
	for _, c := range s.campaigns {
		// Create a shallow copy of the campaign object
		copyObj := *c
		res = append(res, &copyObj)
	}
	return res
}

