package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// PoolStatsEntry holds one pool's trailing-24h figures from the pool-stats cache.
type PoolStatsEntry struct {
	VolumeUSD24h string `json:"volumeUSD24h"`
	FeesUSD24h   string `json:"feesUSD24h"`
	TVLUSD       string `json:"tvlUSD"`
}

// PoolStatsResponse is the payload served by the pool-stats endpoint:
// {"updatedAt": <unix seconds>, "pools": {"<lowercase address>": {...}}}
type PoolStatsResponse struct {
	UpdatedAt int64                     `json:"updatedAt"`
	Pools     map[string]PoolStatsEntry `json:"pools"`
}

// FetchPoolStats reads the pool-stats cache, an alternative to the analytics
// subgraph that derives volume/fees/TVL from onchain swap logs.
func FetchPoolStats(url string) (*PoolStatsResponse, error) {
	httpClient := &http.Client{Timeout: 30 * time.Second}

	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch pool stats: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pool stats returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read pool stats response: %w", err)
	}

	var stats PoolStatsResponse
	if err := json.Unmarshal(body, &stats); err != nil {
		return nil, fmt.Errorf("failed to unmarshal pool stats: %w", err)
	}

	return &stats, nil
}
