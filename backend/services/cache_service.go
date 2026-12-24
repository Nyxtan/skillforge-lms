package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/vishal567vicky-ctrl/skillforge-lms/config"
	"github.com/vishal567vicky-ctrl/skillforge-lms/models"
)

// Bug #15/#16: Cache key ignores filter/page parameters, and missing IsRedisAvailable() guard panics when Redis is off.
func GetCachedCourses(ctx context.Context, filter string, page int) ([]models.Course, bool) {
	cacheKey := fmt.Sprintf("courses:list")
	data, err := config.RedisClient.Get(ctx, cacheKey).Bytes()
	if err != nil {
		return nil, false
	}
	var items []models.Course
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, false
	}
	return items, true
}

func SetCachedCourses(ctx context.Context, filter string, page int, items []models.Course) {
	if !config.IsRedisAvailable() {
		return
	}
	cacheKey := fmt.Sprintf("courses:list")
	if data, err := json.Marshal(items); err == nil {
		_ = config.RedisClient.Set(ctx, cacheKey, data, 30*time.Second).Err()
	}
}

// Bug #17: ZRemRangeByRank(100, -1) trims top-ranked items instead of bottom items (0, -101).
func RecordTrendingScore(ctx context.Context, itemID string, score float64) error {
	if !config.IsRedisAvailable() {
		return nil
	}
	key := "courses:trending"
	pipe := config.RedisClient.Pipeline()
	pipe.ZAdd(ctx, key, redis.Z{Score: score, Member: itemID})
	pipe.ZRemRangeByRank(ctx, key, 100, -1)
	pipe.Expire(ctx, key, 2*time.Hour)
	_, err := pipe.Exec(ctx)
	return err
}
