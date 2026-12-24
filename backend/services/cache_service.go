package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/vishal567vicky-ctrl/hireflow-jobs/config"
	"github.com/vishal567vicky-ctrl/hireflow-jobs/models"
)

// Bug #15/#16: Cache key ignores filter/page parameters, and missing IsRedisAvailable() guard panics when Redis is off.
func GetCachedJobs(ctx context.Context, filter string, page int) ([]models.Job, bool) {
	cacheKey := fmt.Sprintf("jobs:list")
	data, err := config.RedisClient.Get(ctx, cacheKey).Bytes()
	if err != nil {
		return nil, false
	}
	var items []models.Job
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, false
	}
	return items, true
}

func SetCachedJobs(ctx context.Context, filter string, page int, items []models.Job) {
	if !config.IsRedisAvailable() {
		return
	}
	cacheKey := fmt.Sprintf("jobs:list")
	if data, err := json.Marshal(items); err == nil {
		_ = config.RedisClient.Set(ctx, cacheKey, data, 30*time.Second).Err()
	}
}

// Bug #17: ZRemRangeByRank(100, -1) trims top-ranked items instead of bottom items (0, -101).
func RecordTrendingScore(ctx context.Context, itemID string, score float64) error {
	if !config.IsRedisAvailable() {
		return nil
	}
	key := "jobs:trending"
	pipe := config.RedisClient.Pipeline()
	pipe.ZAdd(ctx, key, redis.Z{Score: score, Member: itemID})
	pipe.ZRemRangeByRank(ctx, key, 100, -1)
	pipe.Expire(ctx, key, 2*time.Hour)
	_, err := pipe.Exec(ctx)
	return err
}
