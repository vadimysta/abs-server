package repository

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	redis "github.com/redis/go-redis/v9"
)

// RedisClickStore handles ultra-fast click tracking in Redis.
type RedisClickStore struct {
	rdb *redis.Client
}

// NewRedisClickStore creates a new instance of RedisClickStore.
func NewRedisClickStore(rdb *redis.Client) *RedisClickStore {
	return &RedisClickStore{rdb: rdb}
}

const clickKeyPrefix = "campaign:click_buffer:"

// Increment atomically increments the click counter for a campaign in Redis.
func (r *RedisClickStore) Increment(ctx context.Context, campaignID int) error {
	key := fmt.Sprintf("%s%d", clickKeyPrefix, campaignID)
	return r.rdb.Incr(ctx, key).Err()
}

// FlushAll retrieves all click counters from Redis and clears them.
// Returns a map of campaignID -> count.
func (r *RedisClickStore) FlushAll(ctx context.Context) (map[int]int, error) {
	// Scan for keys with our prefix
	var cursor uint64
	results := make(map[int]int)

	for {
		keys, nextCursor, err := r.rdb.Scan(ctx, cursor, clickKeyPrefix+"*", 100).Result()
		if err != nil {
			return nil, err
		}

		for _, key := range keys {
			val, err := r.rdb.GetSet(ctx, key, 0).Result() // Atomic: Get value and reset to 0
			if err != nil {
				continue
			}

			count, _ := strconv.Atoi(val)
			if count > 0 {
				idStr := strings.TrimPrefix(key, clickKeyPrefix)
				id, _ := strconv.Atoi(idStr)
				results[id] = count
			}
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return results, nil
}
