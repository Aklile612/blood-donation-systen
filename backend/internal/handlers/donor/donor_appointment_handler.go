package donor

import (
	"blood-donation-backend/internal/graphql/donor"
	"blood-donation-backend/internal/services"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func BookDonationAppointmentHandler(c *gin.Context){
	UserId:= c.GetString("userID")
	role:= c.GetString("role")
	authHeader:= c.GetHeader("Authorization")

	if role!= "donor"{
		c.JSON(http.StatusUnauthorized,gin.H{"error":"only donors can access this data"})
		return
	}
	var req struct{
		BloodBankID     string    `json:"blood_bank_id" binding:"required"`
		AppointmentDate time.Time `json:"appointment_date" binding:"required"`
	}

	err:= c.ShouldBindBodyWithJSON(&req)
	if err!= nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"invalid payload"})
		return
	}
	tokenParts := strings.Split(authHeader, " ")
	if len(tokenParts) != 2 || strings.ToLower(tokenParts[0]) != "bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
		return
	}
	token := tokenParts[1]
	isEligible,message:= services.CheckEligibility(UserId,token)
	if !isEligible{
		c.JSON(http.StatusForbidden,gin.H{"error":message})
		return
	}
	donorID, err := donor.GetDonorIDByUserID(UserId, token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "donor profile not found"})
		return
	}
	appointmentID,err:= donor.BookDonationAppointment(donorID,req.BloodBankID,req.AppointmentDate,token)

	if err!= nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"error booking appointment","details":err.Error()})
		return
	}

	c.JSON(http.StatusOK,gin.H{
		"message":"successfully added the appointment",
		"appointment_id":appointmentID,
	})
}