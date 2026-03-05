package handlers

import (
	"blood-donation-backend/internal/graphql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterHospitalHandler(c *gin.Context){
	role := c.GetString("role")
	if role != "admin"{
		c.JSON(http.StatusForbidden,gin.H{"message":"only admins are allowed"})
		return
	}
	var req struct {
		UserID      string `json:"user_id" binding:"required"`
		Name        string `json:"name" binding:"required"`
		Address     string `json:"address" binding:"required"`
		ContactInfo string `json:"contact_info"` 
	}

	err:= c.ShouldBindBodyWithJSON(&req)
	if err!= nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":"invalid request"})
		return
	}
	user,err:= graphql.GetUserByID(req.UserID)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"error finding user","detail":err})
		return
	}

	if user.ID == "" {
		c.JSON(http.StatusBadRequest,gin.H{"error":"user not found"})
		return
	}
	hospital,err:= graphql.InsertHospital(user.ID,req.Name,req.Address,req.ContactInfo)
	if err != nil {
		c.JSON(http.StatusInternalServerError,gin.H{"error":"error creating hospital","detail":err})
		return
	}
	c.JSON(http.StatusOK,gin.H{"message":"hospital successfully created","hospital":hospital})
}