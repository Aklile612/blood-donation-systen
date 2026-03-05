package admin

import (
	"blood-donation-backend/internal/graphql/admin"
	"net/http"

	"github.com/gin-gonic/gin"
)

type EmergencyRequest struct{
	BloodType string  `json:"blood_type" binding:"required"`
	Message string	  `json:"message" binding:"required"`
}

func SendEmergencyNotificationHandler(c *gin.Context){
	role:= c.GetString("role")

	if role != "admin"{
		c.JSON(http.StatusForbidden,gin.H{"error":"Admin can only access this"})
		return
	}

	var reqBody EmergencyRequest
	err := c.ShouldBindJSON(&reqBody)

	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
		return
	}

	userIDs,err := admin.GetDonerByBloodType(reqBody.BloodType)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":err.Error()})
		return
	}

	if  len(userIDs) == 0 {
		c.JSON(http.StatusOK,gin.H{"message":"No matching blood type found"})
		return
	}

	err = admin.InsertBulkNotification(userIDs,reqBody.Message)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":err.Error()})
		return
	}

	c.JSON(200,gin.H{
		"message":"Emergency notification sent successfully",
		"sent_to":len(userIDs),
	})
}