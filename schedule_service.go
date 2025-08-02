package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

type ScheduleService struct {
	anilistClient *AnilistClient
	cacheService  *CacheService
	userService   *UserService
}

func NewScheduleService(anilistClient *AnilistClient, cacheService *CacheService, userService *UserService) *ScheduleService {
	return &ScheduleService{
		anilistClient: anilistClient,
		cacheService:  cacheService,
		userService:   userService,
	}
}

func (s *ScheduleService) GetPersonalizedSchedule(ctx context.Context, userID string) (*PersonalizedSchedule, error) {
	// Check cache first
	cached, err := s.cacheService.GetUserSchedule(ctx, userID)
	if err != nil {
		return nil, err
	}
	if cached != nil {
		return cached, nil
	}

	// Get user preferences from database
	userPrefs, err := s.userService.GetUserPreferences(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user preferences: %w", err)
	}

	// Get user settings
	settings, err := s.userService.GetPreferenceSettings(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user settings: %w", err)
	}

	// Get weekly schedule
	weeklySchedule, err := s.getOrFetchWeeklySchedule(ctx)
	if err != nil {
		return nil, err
	}

	// Filter based on user preferences and settings
	personalizedSchedule := s.filterScheduleForUser(weeklySchedule, userPrefs, settings)

	// Cache the result
	if err := s.cacheService.SetUserSchedule(ctx, userID, personalizedSchedule); err != nil {
		log.Printf("Failed to cache user schedule: %v", err)
	}

	return personalizedSchedule, nil
}

func (s *ScheduleService) filterScheduleForUser(schedules []AiringSchedule, userPrefs *UserPreferences, settings *UserPreferenceSettings) *PersonalizedSchedule {
	// Create a map for quick lookup
	savedShowsMap := make(map[int]bool)
	for _, showID := range userPrefs.SavedShows {
		savedShowsMap[showID] = true
	}

	// Group schedules by day
	daySchedules := make(map[string][]AiringSchedule)

	for _, schedule := range schedules {
		// Only include shows the user has saved
		if !savedShowsMap[schedule.Media.ID] {
			continue
		}

		// Apply user settings filters
		if settings.HideAdult && schedule.Media.IsAdult {
			continue
		}

		// Filter by preferred formats if specified
		if len(settings.PreferredFormats) > 0 {
			formatMatch := false
			for _, format := range settings.PreferredFormats {
				if schedule.Media.Format == format {
					formatMatch = true
					break
				}
			}
			if !formatMatch {
				continue
			}
		}

		// Convert unix timestamp to day
		airingTime := time.Unix(schedule.AiringAt, 0)
		dayKey := airingTime.Format("2006-01-02")

		daySchedules[dayKey] = append(daySchedules[dayKey], schedule)
	}

	return &PersonalizedSchedule{
		UserID:    userPrefs.UserID,
		Generated: time.Now(),
		Days:      daySchedules,
	}
}

func (s *ScheduleService) getOrFetchWeeklySchedule(ctx context.Context) ([]AiringSchedule, error) {
	// Check cache first
	cached, err := s.cacheService.GetWeeklySchedule(ctx)
	if err != nil {
		return nil, err
	}
	if cached != nil {
		return cached, nil
	}

	// Fetch from API
	startTime, endTime := getWeekRange()
	schedules, err := s.anilistClient.FetchAllSchedules(ctx, startTime, endTime)
	if err != nil {
		return nil, err
	}

	// Cache the result
	if err := s.cacheService.SetWeeklySchedule(ctx, schedules); err != nil {
		log.Printf("Failed to cache weekly schedule: %v", err)
	}

	return schedules, nil
}

func (s *ScheduleService) RefreshCache(ctx context.Context) error {
	startTime, endTime := getWeekRange()
	schedules, err := s.anilistClient.FetchAllSchedules(ctx, startTime, endTime)
	if err != nil {
		return fmt.Errorf("failed to fetch schedules: %w", err)
	}

	if err := s.cacheService.SetWeeklySchedule(ctx, schedules); err != nil {
		return fmt.Errorf("failed to cache schedules: %w", err)
	}

	return nil
}

func (s *ScheduleService) StartDailyCacheRefresh(ctx context.Context) {
	// Initial refresh
	if err := s.RefreshCache(ctx); err != nil {
		log.Printf("Initial cache refresh failed: %v", err)
	}

	// Calculate time until next midnight
	now := time.Now()
	nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	timeUntilMidnight := time.Until(nextMidnight)

	// Wait until midnight for first refresh
	time.Sleep(timeUntilMidnight)

	// Then refresh every 24 hours
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := s.RefreshCache(ctx); err != nil {
				log.Printf("Cache refresh failed: %v", err)
			} else {
				log.Println("Cache refreshed successfully")
			}
		case <-ctx.Done():
			return
		}
	}
}

func getWeekRange() (int64, int64) {
	startOfWeek := time.Now()
	startOfWeek = time.Date(startOfWeek.Year(), startOfWeek.Month(), startOfWeek.Day(), 0, 0, 0, 0, startOfWeek.Location())

	endOfWeek := startOfWeek.AddDate(0, 0, 6)
	endOfWeek = time.Date(endOfWeek.Year(), endOfWeek.Month(), endOfWeek.Day(), 23, 59, 59, 999999999, endOfWeek.Location())

	return startOfWeek.Unix(), endOfWeek.Unix()
}
