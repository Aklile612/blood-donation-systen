package bloodbankstaff

import (
bloodbankstaff "blood-donation-backend/internal/graphql/blood_bank_staff"
"blood-donation-backend/internal/services"
"net/http"
"strings"

"github.com/gin-gonic/gin"
)

type LabResultRequest struct {
DonationID              string `json:"donation_id" binding:"required"`
DiseaseScreeningResults string `json:"disease_screening_results" binding:"required"`
BloodType               string `json:"blood_type" binding:"required"`
}

func RecordLabResultHandler(c *gin.Context) {
role := c.GetString("role")
workplaceID := c.GetString("workplaceID")
authHeader := c.GetHeader("Authorization")

if role != "blood_bank_staff" {
c.JSON(http.StatusForbidden, gin.H{"error": "Only blood bank staff can access"})
return
}

var req LabResultRequest
if err := c.ShouldBindJSON(&req); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "msg": err.Error()})
return
}

// Use our service to automatically approve/reject based on diseases
evaluation := services.EvaluateHealthChech(13.0, "120/80", req.DiseaseScreeningResults) // Vitals are bypassed here for checking safety

status := "rejected"
if evaluation.IsSafe {
status = "approved"
}

tokenParts := strings.Split(authHeader, " ")
if len(tokenParts) != 2 || strings.ToLower(tokenParts[0]) != "bearer" {
c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header"})
return
}
token := tokenParts[1]

input := bloodbankstaff.LabResultInput{
DiseaseScreeningResults: req.DiseaseScreeningResults,
IsSafe:                  evaluation.IsSafe,
BloodType:               req.BloodType,
}

err := bloodbankstaff.UpdateLabResults(req.DonationID, input, status, workplaceID, token)
if err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record lab results", "msg": err.Error()})
return
}

c.JSON(http.StatusOK, gin.H{
"message":      "Lab results processed.",
"is_safe":      evaluation.IsSafe,
"new_status":   status,
"blood_type":   req.BloodType,
})
}
