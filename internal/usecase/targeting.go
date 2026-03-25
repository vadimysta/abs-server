package usecase

import "adserver/internal/domain"

// TargetingService handles campaign matching logic against user profile.
type TargetingService struct{}

func NewTargetingService() *TargetingService {
	return &TargetingService{}
}

// FilterCampaigns returns a list of campaigns that match user's country and browser.
func (s *TargetingService) FilterCampaigns(campaigns []*domain.Campaign, user *domain.User) []*domain.Campaign {
	var matched []*domain.Campaign
	for _, c := range campaigns {
		if s.countryMatch(c.Targeting.Countries, user.Country) &&
			s.browserMatch(c.Targeting.Browsers, user.Browser) {
			matched = append(matched, c)
		}
	}
	return matched
}

func (s *TargetingService) countryMatch(countries []string, userCountry string) bool {
	// If no countries are defined OR it contains an empty string (wildcard), it's a match.
	if len(countries) == 0 {
		return true
	}
	for _, c := range countries {
		if c == "" || c == userCountry {
			return true
		}
	}
	return false
}

func (s *TargetingService) browserMatch(browsers []string, userBrowser string) bool {
	// If no browsers are defined OR it contains an empty string (wildcard), it's a match.
	if len(browsers) == 0 {
		return true
	}
	for _, b := range browsers {
		if b == "" || b == userBrowser {
			return true
		}
	}
	return false
}
