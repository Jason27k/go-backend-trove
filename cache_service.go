// cache_service.go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
)

type CacheService struct {
	redis *redis.Client
}

func NewCacheService(redis *redis.Client) *CacheService {
	return &CacheService{redis: redis}
}

func (s *CacheService) SetWeeklySchedule(ctx context.Context, schedules []AiringSchedule) error {
	data, err := json.Marshal(schedules)
	if err != nil {
		return fmt.Errorf("failed to marshal schedules: %w", err)
	}

	// Cache until next midnight
	expiration := time.Until(getNextMidnight())

	return s.redis.Set(ctx, "weekly_schedule", data, expiration).Err()
}

func (s *CacheService) GetWeeklySchedule(ctx context.Context) ([]AiringSchedule, error) {
	data, err := s.redis.Get(ctx, "weekly_schedule").Result()
	if err == redis.Nil {
		return nil, nil // Cache miss
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get from cache: %w", err)
	}

	var schedules []AiringSchedule
	if err := json.Unmarshal([]byte(data), &schedules); err != nil {
		return nil, fmt.Errorf("failed to unmarshal schedules: %w", err)
	}

	return schedules, nil
}

func (s *CacheService) SetUserSchedule(ctx context.Context, userID string, schedule *PersonalizedSchedule) error {
	data, err := json.Marshal(schedule)
	if err != nil {
		return fmt.Errorf("failed to marshal schedule: %w", err)
	}

	key := fmt.Sprintf("user_schedule:%s", userID)
	expiration := time.Until(getNextMidnight())

	return s.redis.Set(ctx, key, data, expiration).Err()
}

func (s *CacheService) GetUserSchedule(ctx context.Context, userID string) (*PersonalizedSchedule, error) {
	key := fmt.Sprintf("user_schedule:%s", userID)
	data, err := s.redis.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil // Cache miss
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get from cache: %w", err)
	}

	var schedule PersonalizedSchedule
	if err := json.Unmarshal([]byte(data), &schedule); err != nil {
		return nil, fmt.Errorf("failed to unmarshal schedule: %w", err)
	}
	log.Printf("Cache hit for user %s", userID)
	return &schedule, nil
}

func getNextMidnight() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
}
