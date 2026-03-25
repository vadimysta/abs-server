package domain

// Targeting defines criteria for campaign matching.
type Targeting struct {
	Countries []string `json:"countries"`
	Browsers  []string `json:"browsers"`
}

// Campaign represents an advertisement offer.
type Campaign struct {
        ID        int       `json:"id"`
        ClickURL  string    `json:"click_url"`
        Price     float64   `json:"price"`
        Clicks    int       `json:"clicks"`
        Targeting Targeting `json:"targeting"`
}

// CampaignRepository defines the expected behavior for campaign storage.
type CampaignRepository interface {
        Add(c *Campaign)
        GetAll() []*Campaign
        IncrementClicks(id int)
        IncrementClicksBy(id int, delta int)
        Delete(id int) error
}

