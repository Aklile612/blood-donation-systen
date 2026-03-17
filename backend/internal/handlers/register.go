package handlers

import (
	"blood-donation-backend/internal/auth"
	"blood-donation-backend/internal/graphql"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DonerRegisterRequest struct {
        FullName         string `json:"full_name" binding:"required"`
        Email            string `json:"email" binding:"required"`
        Password         string `json:"password" binding:"required"`
        PhoneNumber      string `json:"phone_number" binding:"required"`
        FaydaID          string `json:"fayda_id" binding:"required"`
        BloodType        string `json:"blood_type" binding:"required"`
        DateOfBirth      string `json:"date_of_birth" binding:"required"`
        Address          string `json:"address" `
        LastDonationDate string `json:"last_donation_date"`
}

func RegisterDonerHandler(c *gin.Context) {
        var req DonerRegisterRequest

        err := c.ShouldBindBodyWithJSON(&req)
        if err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
                return
        }
        hashedPassword, err := auth.HashPassword(req.Password)

        if err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "error hashing error"})
                return
        }
        user, err := graphql.InsertUser(req.FullName, req.Email, hashedPassword, "donor", req.PhoneNumber)

        if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error saving user", "details": err.Error()})
		return
	}
	if user.ID == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user ID is empty"})
		return
	}
	doner, err := graphql.InserDoner(user.ID, req.FaydaID, req.BloodType, req.DateOfBirth, req.Address, req.LastDonationDate)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error saving doner", "details": err.Error()})
		return
	}
	token, err := auth.GenerateJWT(user.ID, "donor", "", user.Email, user.FullName)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error generating token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "OK", "token": token, "user": user, "doner": doner})
}
