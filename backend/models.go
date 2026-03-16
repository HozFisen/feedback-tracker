package main

import (
	"time"
)

// FeedbackStatus represents the status of a feedback item
type FeedbackStatus string

const (
	StatusOpen       FeedbackStatus = "open"
	StatusInProgress FeedbackStatus = "in-progress"
	StatusResolved   FeedbackStatus = "resolved"
)

// Sentiment represents the sentiment of feedback
type Sentiment string

const (
	SentimentPositive Sentiment = "positive"
	SentimentNegative Sentiment = "negative"
	SentimentNeutral  Sentiment = "neutral"
)

// Category represents the category of feedback
type Category string

const (
	CategoryBug         Category = "Bug"
	CategoryFeature     Category = "Feature"
	CategoryUX          Category = "UX"
	CategoryPerformance Category = "Performance"
	CategoryOther       Category = "Other"
)

// Feedback represents a feedback item
type Feedback struct {
	ID            string         `json:"id"`
	Text          string         `json:"text"`
	Status        FeedbackStatus `json:"status"`
	Sentiment     Sentiment      `json:"sentiment"`
	Category      Category       `json:"category"`
	ActionSummary string         `json:"action_summary"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// CreateFeedbackRequest represents the request to create a new feedback
type CreateFeedbackRequest struct {
	Text string `json:"text" binding:"required"`
}

// UpdateFeedbackRequest represents the request to update feedback status
type UpdateFeedbackRequest struct {
	Status FeedbackStatus `json:"status" binding:"required"`
}

// AIEnrichmentResponse represents the response from AI enrichment
type AIEnrichmentResponse struct {
	Sentiment     Sentiment `json:"sentiment"`
	Category      Category  `json:"category"`
	ActionSummary string    `json:"action_summary"`
}
