package handlers

import (
	"blood-donation-backend/internal/auth"
	"blood-donation-backend/internal/graphql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func StaffChangePasswordHandler(c *gin.Context){

	userID:=c.GetString("userID")
	role:=c.GetString("role")

	if role!= "hospital_staff" && role != "blood_bank_staff"{
		c.JSON(http.StatusForbidden,gin.H{"error":"unauthorized role"})
		return
	}
	var req struct{
		NewPassword		string		`json:"new_password" binding:"required"`
	}

	err:= c.ShouldBindBodyWithJSON(&req)
	if err!= nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"invalid payload"})
		return
	}

	hashedPassword,err:= auth.HashPassword(req.NewPassword)
	if err!= nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"error hashing passoword"})
		return
	}

	err = graphql.UpdatePassword(userID,hashedPassword)
	if err!= nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"error updating passowrd","detail":err})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Password updated successfully",
	})
}