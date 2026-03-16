package main

import "errors"

var (
	ErrFeedbackNotFound = errors.New("feedback not found")
	ErrInvalidStatus    = errors.New("invalid feedback status")
	ErrAIEnrichment     = errors.New("failed to enrich feedback with AI")
)
