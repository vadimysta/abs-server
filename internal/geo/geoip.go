package geo

import (
	"log/slog"
	"net"

	geoip2 "github.com/oschwald/geoip2-golang"
)

// MaxMindGeoIP implements domain.GeoIPService using MaxMind database.
type MaxMindGeoIP struct {
	db *geoip2.Reader
}

// NewMaxMindGeoIP initializes and returns a new GeoIP service.
func NewMaxMindGeoIP(dbPath string) (*MaxMindGeoIP, error) {
	db, err := geoip2.Open(dbPath)
	if err != nil {
		slog.Error("Failed to open GeoIP database", "path", dbPath, "error", err)
		return nil, err
	}
	slog.Info("GeoIP database initialized", "path", dbPath)
	return &MaxMindGeoIP{db: db}, nil
}

// GetCountryByIP returns ISO country code for the given IP address.
func (g *MaxMindGeoIP) GetCountryByIP(ipStr string) string {
	if g.db == nil {
		return ""
	}
	ip := net.ParseIP(ipStr)
	record, err := g.db.Country(ip)
	if err != nil {
		return ""
	}
	return record.Country.IsoCode
}

// Close releases the database resources.
func (g *MaxMindGeoIP) Close() error {
	if g.db != nil {
		return g.db.Close()
	}
	return nil
}
