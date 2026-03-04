package bloodbankstaff

import (
	bloodbankstaff "blood-donation-backend/internal/graphql/blood_bank_staff"
	"blood-donation-backend/internal/services"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type RecordDonationRequest struct {
	DonationID              string  `json:"donation_id" binding:"required"`
	Hemoglobin              float64 `json:"hemoglobin" binding:"required"`
	BloodPressure           string  `json:"blood_pressure" binding:"required"`
	DiseaseScreeningResults string  `json:"disease_screening_results" binding:"required"`
}

func RecordDonationHandler(c *gin.Context) {
	userID := c.GetString("userID")
	role := c.GetString("role")
	workplaceID := c.GetString("workplaceID")
	authHeader := c.GetHeader("Authorization")
	if role != "blood_bank_staff" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Only blood bank staff can access",
		})
		return
	}

	if workplaceID == "" {
		c.JSON(http.StatusForbidden, gin.H{"error": "staff must belong to a blood bank"})
		return
	}

	var req RecordDonationRequest
	err := c.ShouldBindJSON(&req)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error binding json", "msg": err.Error()})
		return
	}
	evaluation := services.EvaluateHealthChech(req.Hemoglobin, req.BloodPressure, req.DiseaseScreeningResults)
	status := "rejected"
	if evaluation.IsSafe {
		status = "approved"
	}
	input := bloodbankstaff.HealthCheckInput{
		Hemoglobin:              req.Hemoglobin,
		BloodPressure:           req.BloodPressure,
		DiseaseScreeningResults: req.DiseaseScreeningResults,
		IsSafe:                  evaluation.IsSafe,
	}

	tokenParts := strings.Split(authHeader, " ")
	if len(tokenParts) != 2 || strings.ToLower(tokenParts[0]) != "bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
		return
	}
	token := tokenParts[1]

	err = bloodbankstaff.RecordDonationAndHealthCheck(req.DonationID, input, status, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record donation", "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Donation processed successfully",
		"is_safe":      evaluation.IsSafe,
		"status":       status,
		"processed_by": userID,
	})

}
