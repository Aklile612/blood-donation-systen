package bloodbankstaff

import (
	bloodbankstaff "blood-donation-backend/internal/graphql/blood_bank_staff"
	"blood-donation-backend/internal/services"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type WalkinDonationRequests struct {
	DonorID                 string  `json:"donor_id" binding:"required"`
	Hemoglobin              float64 `json:"hemoglobin" binding:"required"`
	BloodPressure           string  `json:"blood_pressure" binding:"required"`
	DiseaseScreeningResults string  `json:"disease_screening_results" binding:"required"`
}

func RecordWalkinDonationHandler(c *gin.Context) {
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

	var reqBody WalkinDonationRequests

	err := c.ShouldBindJSON(&reqBody)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tokenParts := strings.Split(authHeader, " ")
	if len(tokenParts) != 2 || strings.ToLower(tokenParts[0]) != "bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
		return
	}
	token := tokenParts[1]
	donationID, err := bloodbankstaff.CreateWalkinDonation(reqBody.DonorID, workplaceID, token)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	evaluation := services.EvaluateHealthChech(reqBody.Hemoglobin, reqBody.BloodPressure, reqBody.DiseaseScreeningResults)
	status := "rejected"
	if evaluation.IsSafe {
		status = "approved"
	}

	input := bloodbankstaff.HealthCheckInput{
		Hemoglobin:              reqBody.Hemoglobin,
		BloodPressure:           reqBody.BloodPressure,
		DiseaseScreeningResults: reqBody.DiseaseScreeningResults,
		IsSafe:                  evaluation.IsSafe,
	}
	err = bloodbankstaff.RecordDonationAndHealthCheck(donationID, input, status, token)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message":     "Walk-in donation recorded successfully",
		"donation_id": donationID,
	})
}
