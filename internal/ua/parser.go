package ua

import (
	"github.com/ua-parser/uap-go/uaparser"
)

// StandardUAParser implements domain.UAParser.
type StandardUAParser struct {
	parser *uaparser.Parser
}

// NewUAParser creates and returns a new User-Agent parser.
func NewUAParser() (*StandardUAParser, error) {
	parser := uaparser.NewFromSaved()
	return &StandardUAParser{parser: parser}, nil
}

// ParseBrowser extracts the browser family from the User-Agent string.
func (p *StandardUAParser) ParseBrowser(userAgent string) string {
	if p.parser == nil {
		return "Unknown"
	}
	client := p.parser.Parse(userAgent)
	return client.UserAgent.Family
}
