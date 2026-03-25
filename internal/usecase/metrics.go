package usecase

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HttpRequestsTotal tracks total number of HTTP requests.
	HttpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "The total number of HTTP requests",
	}, []string{"status", "path"})

	// HttpRequestDuration tracks the latency of HTTP requests.
	HttpRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "The duration of HTTP requests in seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"path"})
)

// BusinessMetrics holds custom Prometheus collectors for Ad Server logic.
type BusinessMetrics struct {
	CampaignsMatched prometheus.Counter
	AuctionsWon      *prometheus.CounterVec
}

// NewBusinessMetrics initializes and registers custom metrics.
func NewBusinessMetrics() *BusinessMetrics {
	return &BusinessMetrics{
		CampaignsMatched: promauto.NewCounter(prometheus.CounterOpts{
			Name: "ad_server_campaigns_matched_total",
			Help: "The total number of campaigns that passed targeting filters",
		}),
		AuctionsWon: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "ad_server_auctions_won_total",
			Help: "The total number of auctions won, partitioned by campaign ID",
		}, []string{"campaign_id"}),
	}
}
