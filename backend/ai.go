package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// OpenAI API request structure
type openaiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openaiRequest struct {
	Model       string          `json:"model"`
	Messages    []openaiMessage `json:"messages"`
	Temperature float32         `json:"temperature"`
}

type openaiChoice struct {
	Message openaiMessage `json:"message"`
}

type openaiResponse struct {
	Choices []openaiChoice `json:"choices"`
}

func enrichWithAI(feedback *Feedback) (*AIEnrichmentResponse, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		// If no API key, return default values for testing
		return &AIEnrichmentResponse{
			Sentiment:     SentimentNeutral,
			Category:      CategoryOther,
			ActionSummary: "Review and prioritize this feedback item.",
		}, nil
	}

	prompt := fmt.Sprintf(`Analyze the following product feedback and respond with a JSON object containing exactly these fields:
- sentiment: one of "positive", "negative", or "neutral"
- category: one of "Bug", "Feature", "UX", "Performance", or "Other"
- action_summary: a one-sentence recommended action

Feedback: "%s"

Respond ONLY with valid JSON, no additional text.`, feedback.Text)

	client := &http.Client{}
	payload := openaiRequest{
		Model: "gpt-3.5-turbo",
		Messages: []openaiMessage{
			{Role: "user", Content: prompt},
		},
		Temperature: 0.3,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		println("AI enrichment marshal error:", err.Error())
		// Return defaults on error instead of failing
		return &AIEnrichmentResponse{
			Sentiment:     SentimentNeutral,
			Category:      CategoryOther,
			ActionSummary: "Review and prioritize this feedback item.",
		}, nil
	}

	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		println("AI enrichment request error:", err.Error())
		// Return defaults on error instead of failing
		return &AIEnrichmentResponse{
			Sentiment:     SentimentNeutral,
			Category:      CategoryOther,
			ActionSummary: "Review and prioritize this feedback item.",
		}, nil
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		println("AI enrichment API call error:", err.Error())
		// Return defaults on error instead of failing
		return &AIEnrichmentResponse{
			Sentiment:     SentimentNeutral,
			Category:      CategoryOther,
			ActionSummary: "Review and prioritize this feedback item.",
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		println("AI enrichment API error: status", resp.StatusCode, "body:", string(bodyBytes))
		// Return defaults on API error instead of failing
		return &AIEnrichmentResponse{
			Sentiment:     SentimentNeutral,
			Category:      CategoryOther,
			ActionSummary: "Review and prioritize this feedback item.",
		}, nil
	}

	var openaiResp openaiResponse
	if err := json.NewDecoder(resp.Body).Decode(&openaiResp); err != nil {
		println("AI enrichment decode error:", err.Error())
		// Return defaults on error instead of failing
		return &AIEnrichmentResponse{
			Sentiment:     SentimentNeutral,
			Category:      CategoryOther,
			ActionSummary: "Review and prioritize this feedback item.",
		}, nil
	}

	if len(openaiResp.Choices) == 0 {
		println("AI enrichment no choices in response")
		// Return defaults on error instead of failing
		return &AIEnrichmentResponse{
			Sentiment:     SentimentNeutral,
			Category:      CategoryOther,
			ActionSummary: "Review and prioritize this feedback item.",
		}, nil
	}

	var result AIEnrichmentResponse
	if err := json.Unmarshal([]byte(openaiResp.Choices[0].Message.Content), &result); err != nil {
		println("AI enrichment unmarshal error:", err.Error())
		// Return defaults on error instead of failing
		return &AIEnrichmentResponse{
			Sentiment:     SentimentNeutral,
			Category:      CategoryOther,
			ActionSummary: "Review and prioritize this feedback item.",
		}, nil
	}

	return &result, nil
}
