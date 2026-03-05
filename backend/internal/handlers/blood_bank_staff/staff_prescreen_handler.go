package bloodbankstaff

import (
	bloodbankstaff "blood-donation-backend/internal/graphql/blood_bank_staff"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type PreScreenRequest struct {
	DonationID    string  `json:"donation_id" binding:"required"`
	Hemoglobin    float64 `json:"hemoglobin" binding:"required"`
	BloodPressure string  `json:"blood_pressure" binding:"required"`
}

func RecordPreScreenHandler(c *gin.Context) {
	role := c.GetString("role")
	workplaceID := c.GetString("workplaceID")
	authHeader := c.GetHeader("Authorization")

	if role != "blood_bank_staff" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only blood bank staff can access"})
		return
	}

	if workplaceID == "" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Staff must belong to a blood bank"})
		return
	}

	var req PreScreenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "msg": err.Error()})
		return
	}

	tokenParts := strings.Split(authHeader, " ")
	if len(tokenParts) != 2 || strings.ToLower(tokenParts[0]) != "bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header"})
		return
	}
	token := tokenParts[1]

	input := bloodbankstaff.PreScreenInput{
		Hemoglobin:    req.Hemoglobin,
		BloodPressure: req.BloodPressure,
	}

	err := bloodbankstaff.RecordPreScreenVitals(req.DonationID, input, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record pre-screen vitals", "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Pre-screen vitals recorded. Blood now testing.",
		"donation_id": req.DonationID,
		"new_status":  "testing",
	})
}
