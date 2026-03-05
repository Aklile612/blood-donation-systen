package handlers

import (
	"blood-donation-backend/internal/graphql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterBloodBankHandler(c *gin.Context){
	role := c.GetString("role")
	if role != "admin"{
		c.JSON(http.StatusForbidden,gin.H{"message":"only admins are allowed"})
		return
	}
	var req struct{
		UserID      string `json:"user_id" binding:"required"`
		Name        string `json:"name" binding:"required"`
		Location     string `json:"location" binding:"required"`
		ContactInfo string `json:"contact_info"`
	}

	err:= c.ShouldBindBodyWithJSON(&req)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"invalid payload"})
		return
	}
	user,err:= graphql.GetUserByID(req.UserID)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"invalid request"})
		return
	}
	if user.ID == "" {
		c.JSON(http.StatusBadRequest,gin.H{"error":"cannot find user"})
		return
	}
	bloodBank,err:= graphql.InsertBloodBank(user.ID,req.Name,req.Location,req.ContactInfo)

	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"error creating blood back","details":err})
		return
	}

	c.JSON(http.StatusOK,gin.H{"message":"successfully created blood bank","blood bank":bloodBank})

}