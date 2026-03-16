package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// createFeedback handles POST /api/feedback
func createFeedback(c *gin.Context) {
	var req CreateFeedbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "text is required"})
		return
	}

	// Create feedback in database
	feedback, err := db.CreateFeedback(req.Text)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create feedback"})
		return
	}

	// Enrich with AI (in background)
	go func() {
		enrichment, _ := enrichWithAI(feedback)
		if enrichment != nil {
			db.EnrichFeedback(feedback.ID, enrichment)
		}
	}()

	c.JSON(http.StatusCreated, feedback)
}

// listFeedback handles GET /api/feedback
func listFeedback(c *gin.Context) {
	feedbackList, err := db.ListFeedback()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list feedback"})
		return
	}

	if feedbackList == nil {
		feedbackList = []*Feedback{}
	}

	c.JSON(http.StatusOK, feedbackList)
}

// getFeedback handles GET /api/feedback/:id
func getFeedback(c *gin.Context) {
	id := c.Param("id")

	feedback, err := db.GetFeedback(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "feedback not found"})
		return
	}

	c.JSON(http.StatusOK, feedback)
}

// updateFeedback handles PATCH /api/feedback/:id
func updateFeedback(c *gin.Context) {
	id := c.Param("id")

	var req UpdateFeedbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	// Validate status
	validStatuses := map[FeedbackStatus]bool{
		StatusOpen:       true,
		StatusInProgress: true,
		StatusResolved:   true,
	}

	if !validStatuses[req.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status. Must be one of: open, in-progress, resolved"})
		return
	}

	// Get feedback
	feedback, err := db.GetFeedback(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "feedback not found"})
		return
	}

	// Update status
	feedback.Status = req.Status

	if err := db.UpdateFeedback(id, feedback); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update feedback"})
		return
	}

	c.JSON(http.StatusOK, feedback)
}

// deleteFeedback handles DELETE /api/feedback/:id
func deleteFeedback(c *gin.Context) {
	id := c.Param("id")

	if err := db.DeleteFeedback(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "feedback not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "feedback deleted"})
}
