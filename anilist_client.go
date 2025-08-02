// anilist_client.go
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const anilistURL = "https://graphql.anilist.co"

type AnilistClient struct {
	httpClient *http.Client
}

func NewAnilistClient() *AnilistClient {
	return &AnilistClient{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *AnilistClient) FetchSchedule(ctx context.Context, startTime, endTime int64, page int) (*CalendarQueryResponse, error) {
	query := `
	query ($weekStart: Int, $weekEnd: Int, $page: Int) {
		Page(page: $page) {
			pageInfo {
				hasNextPage
				total
			}
			airingSchedules(airingAt_greater: $weekStart, airingAt_lesser: $weekEnd) {
				id
				episode
				airingAt
				media {
					id
					idMal
					title {
						romaji
						native
						english
					}
					status
					season
					format
					genres
					duration
					episodes
					type
					averageScore
					description
					isAdult
					bannerImage
					coverImage {
						extraLarge
						color
					}
				}
			}
		}
	}`

	variables := map[string]interface{}{
		"weekStart": startTime,
		"weekEnd":   endTime,
		"page":      page,
	}

	requestBody := map[string]interface{}{
		"query":     query,
		"variables": variables,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", anilistURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var response CalendarQueryResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Deduplicate by media ID
	seen := make(map[int]bool)
	deduped := []AiringSchedule{}
	for _, schedule := range response.Data.Page.AiringSchedules {
		if !seen[schedule.Media.ID] {
			seen[schedule.Media.ID] = true
			deduped = append(deduped, schedule)
		}
	}
	response.Data.Page.AiringSchedules = deduped

	return &response, nil
}

func (c *AnilistClient) FetchAllSchedules(ctx context.Context, startTime, endTime int64) ([]AiringSchedule, error) {
	var allSchedules []AiringSchedule
	page := 1

	for {
		response, err := c.FetchSchedule(ctx, startTime, endTime, page)
		if err != nil {
			return nil, err
		}

		allSchedules = append(allSchedules, response.Data.Page.AiringSchedules...)

		if !response.Data.Page.PageInfo.HasNextPage {
			break
		}
		page++
	}

	return allSchedules, nil
}
