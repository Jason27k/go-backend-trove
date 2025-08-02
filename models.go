// models.go
package main

import "time"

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
