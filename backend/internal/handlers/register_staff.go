package handlers

import (
	"blood-donation-backend/internal/auth"
	"blood-donation-backend/internal/graphql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterStaffHandler(c *gin.Context) {
	var req struct {
		FullName string `json:"full_name" binding:"required"`
		Email    string `json:"email" binding:"required"`
		Role     string `json:"role" binding:"required"` // hospital_staff / blood_bank_staff
	}

	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	tempPassword := "Temp1234!"
	hashedPassword, err := auth.HashPassword(tempPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error hashing password"})
		return
	}

	user, err := graphql.InsertStaffUser(req.FullName, req.Email, hashedPassword, req.Role)
	if err != nil || user.ID == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating user"})
		return
	}

	// ✅ Use req.Role instead of user.Role
	staffRole := "hospital"
	if req.Role == "blood_bank_staff" {
		staffRole = "blood_bank"
	}
	log.Println("🧠 Mapped staffRole:", staffRole)
	err = graphql.InsertStaff(user.ID, staffRole)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error inserting staff"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "Staff created successfully",
		"temporary_pass": tempPassword,
		"user":           user,
	})
}
