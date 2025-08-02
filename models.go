// models.go
package main

import (
	"database/sql/driver"
	"time"
)

type CalendarQueryResponse struct {
	Data struct {
		Page struct {
			PageInfo        PageInfo         `json:"pageInfo"`
			AiringSchedules []AiringSchedule `json:"airingSchedules"`
		} `json:"Page"`
	} `json:"data"`
}

type PageInfo struct {
	HasNextPage bool `json:"hasNextPage"`
	Total       int  `json:"total"`
}

type AiringSchedule struct {
	ID       int   `json:"id"`
	Episode  int   `json:"episode"`
	AiringAt int64 `json:"airingAt"`
	Media    Media `json:"media"`
}

type Media struct {
	ID           int        `json:"id"`
	IDMal        int        `json:"idMal"`
	Title        Title      `json:"title"`
	Status       string     `json:"status"`
	Season       string     `json:"season"`
	Format       string     `json:"format"`
	Genres       []string   `json:"genres"`
	Duration     int        `json:"duration"`
	Type         string     `json:"type"`
	Episodes     int        `json:"episodes"`
	AverageScore int        `json:"averageScore"`
	Description  string     `json:"description"`
	BannerImage  string     `json:"bannerImage"`
	IsAdult      bool       `json:"isAdult"`
	CoverImage   CoverImage `json:"coverImage"`
}

type Title struct {
	Romaji  string `json:"romaji"`
	Native  string `json:"native"`
	English string `json:"english"`
}

type CoverImage struct {
	ExtraLarge string `json:"extraLarge"`
	Color      string `json:"color"`
}

type PersonalizedSchedule struct {
	UserID    string                      `json:"userId"`
	Generated time.Time                   `json:"generated"`
	Days      map[string][]AiringSchedule `json:"days"`
}

type UserPreferences struct {
	UserID     string `json:"userId"`
	SavedShows []int  `json:"savedShows"`
}

type User struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type SavedShow struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    string    `json:"userId" gorm:"index:idx_user_show,unique"`
	ShowID    int       `json:"showId" gorm:"index:idx_user_show,unique"`
	CreatedAt time.Time `json:"createdAt"`
}

type UserPreferenceSettings struct {
	ID                uint        `json:"id" gorm:"primaryKey"`
	UserID            string      `json:"userId" gorm:"uniqueIndex"`
	NotifyBeforeHours int         `json:"notifyBeforeHours" gorm:"default:1"`
	PreferredLanguage string      `json:"preferredLanguage" gorm:"default:'english'"`
	HideAdult         bool        `json:"hideAdult" gorm:"default:true"`
	PreferredFormats  StringArray `json:"preferredFormats" gorm:"type:text[]"`
	CreatedAt         time.Time   `json:"createdAt"`
	UpdatedAt         time.Time   `json:"updatedAt"`
}

// StringArray is a custom type for PostgreSQL array
type StringArray []string

func (a StringArray) Value() (driver.Value, error) {
	return a, nil
}

func (a *StringArray) Scan(value interface{}) error {
	*a = value.([]string)
	return nil
}
