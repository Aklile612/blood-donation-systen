package doner

import (
	"blood-donation-backend/internal/services"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func BookDonationAppointmentHandler(c *gin.Context){
	UserId:= c.GetString("userID")
	role:= c.GetString("role")
	token:=c.GetHeader("Authorization")

	if role!= "donor"{
		c.JSON(http.StatusUnauthorized,gin.H{"error":"only donors can access this data"})
		return
	}
	var req struct{
		BloodBankID     string    `json:"blood_bank_id" binding:"required"`
		AppointmentDate time.Time `json:"appointment_date" binding:"required"`
	}

	err:= c.ShouldBindBodyWithJSON(&req)
	if err!= "nil"{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"invalid payload"})
		return
	}

	isEligible,message:= services.CalculateEligibility()

}