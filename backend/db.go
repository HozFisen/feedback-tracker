package main

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Database struct {
	mu       sync.RWMutex
	feedback map[string]*Feedback
}

var db *Database

func initDB() {
	db = &Database{
		feedback: make(map[string]*Feedback),
	}
}

func (d *Database) CreateFeedback(text string) (*Feedback, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	id := uuid.New().String()
	now := time.Now()

	feedback := &Feedback{
		ID:        id,
		Text:      text,
		Status:    StatusOpen,
		CreatedAt: now,
		UpdatedAt: now,
	}

	d.feedback[id] = feedback
	return feedback, nil
}

func (d *Database) GetFeedback(id string) (*Feedback, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	feedback, exists := d.feedback[id]
	if !exists {
		return nil, ErrFeedbackNotFound
	}

	return feedback, nil
}

func (d *Database) ListFeedback() ([]*Feedback, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var feedbackList []*Feedback
	for _, f := range d.feedback {
		feedbackList = append(feedbackList, f)
	}

	return feedbackList, nil
}

func (d *Database) UpdateFeedback(id string, feedback *Feedback) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, exists := d.feedback[id]; !exists {
		return ErrFeedbackNotFound
	}

	feedback.UpdatedAt = time.Now()
	d.feedback[id] = feedback
	return nil
}

func (d *Database) DeleteFeedback(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, exists := d.feedback[id]; !exists {
		return ErrFeedbackNotFound
	}

	delete(d.feedback, id)
	return nil
}

// EnrichFeedback updates feedback with AI-generated fields
func (d *Database) EnrichFeedback(id string, enrichment *AIEnrichmentResponse) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	feedback, exists := d.feedback[id]
	if !exists {
		return ErrFeedbackNotFound
	}

	feedback.Sentiment = enrichment.Sentiment
	feedback.Category = enrichment.Category
	feedback.ActionSummary = enrichment.ActionSummary
	feedback.UpdatedAt = time.Now()

	return nil
}
