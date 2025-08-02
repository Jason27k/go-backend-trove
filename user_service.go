package main

import (
	"context"

	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// CreateOrUpdateUser creates a new user or updates existing one
func (s *UserService) CreateOrUpdateUser(ctx context.Context, userID string) error {
	user := User{ID: userID}
	return s.db.WithContext(ctx).Save(&user).Error
}

// SaveShow adds a show to user's saved list
func (s *UserService) SaveShow(ctx context.Context, userID string, showID int) error {
	// Ensure user exists
	if err := s.CreateOrUpdateUser(ctx, userID); err != nil {
		return err
	}

	savedShow := SavedShow{
		UserID: userID,
		ShowID: showID,
	}

	// Use FirstOrCreate to avoid duplicates
	return s.db.WithContext(ctx).FirstOrCreate(&savedShow, SavedShow{UserID: userID, ShowID: showID}).Error
}

// RemoveShow removes a show from user's saved list
func (s *UserService) RemoveShow(ctx context.Context, userID string, showID int) error {
	return s.db.WithContext(ctx).
		Where("user_id = ? AND show_id = ?", userID, showID).
		Delete(&SavedShow{}).Error
}

// GetSavedShows returns all saved shows for a user
func (s *UserService) GetSavedShows(ctx context.Context, userID string) ([]int, error) {
	var savedShows []SavedShow
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).Find(&savedShows).Error; err != nil {
		return nil, err
	}

	showIDs := make([]int, len(savedShows))
	for i, show := range savedShows {
		showIDs[i] = show.ShowID
	}

	return showIDs, nil
}

// GetUserPreferences returns user preferences with saved shows
func (s *UserService) GetUserPreferences(ctx context.Context, userID string) (*UserPreferences, error) {
	showIDs, err := s.GetSavedShows(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &UserPreferences{
		UserID:     userID,
		SavedShows: showIDs,
	}, nil
}

// UpdatePreferenceSettings updates user preference settings
func (s *UserService) UpdatePreferenceSettings(ctx context.Context, userID string, settings *UserPreferenceSettings) error {
	settings.UserID = userID
	return s.db.WithContext(ctx).Save(settings).Error
}

// GetPreferenceSettings gets user preference settings
func (s *UserService) GetPreferenceSettings(ctx context.Context, userID string) (*UserPreferenceSettings, error) {
	var settings UserPreferenceSettings
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).FirstOrCreate(&settings, UserPreferenceSettings{UserID: userID}).Error
	return &settings, err
}

// BulkSaveShows adds multiple shows at once
func (s *UserService) BulkSaveShows(ctx context.Context, userID string, showIDs []int) error {
	// Ensure user exists
	if err := s.CreateOrUpdateUser(ctx, userID); err != nil {
		return err
	}

	// Use transaction for bulk insert
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, showID := range showIDs {
			savedShow := SavedShow{
				UserID: userID,
				ShowID: showID,
			}
			if err := tx.FirstOrCreate(&savedShow, SavedShow{UserID: userID, ShowID: showID}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetUserStats returns statistics about user's saved shows
func (s *UserService) GetUserStats(ctx context.Context, userID string) (map[string]interface{}, error) {
	var count int64
	if err := s.db.WithContext(ctx).Model(&SavedShow{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"totalSavedShows": count,
		"userId":          userID,
	}

	return stats, nil
}
