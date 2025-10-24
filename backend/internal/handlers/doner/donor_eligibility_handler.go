package doner

import (
	
	"blood-donation-backend/internal/graphql/doner"
	"blood-donation-backend/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetEligibilityHandler(c *gin.Context){
	donerID:= c.GetString("userID")
	role:= c.GetString("role")
	token:= c.GetHeader("Authorization")

	if role != "doner"{
		c.JSON(http.StatusForbidden,gin.H{"error":"only doners can check their eligibility"})
		return
	}
	lastDonationDate,err:= doner.GetLastDonationDate(donerID,token)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"error finding last donation date","detail":err})
		return
	}
	status,daysLeft := services.CalculateEligibility(lastDonationDate)

	c.JSON(http.StatusOK,gin.H{
		"can_donate": daysLeft <= 0,
		"message":    status,
		"days_left":  daysLeft,
	})
}