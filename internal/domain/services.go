package domain

// GeoIPService defines the interface for detecting country by IP.
type GeoIPService interface {
	GetCountryByIP(ip string) string
}

// UAParser defines the interface for parsing browser information from User-Agent.
type UAParser interface {
	ParseBrowser(ua string) string
}
