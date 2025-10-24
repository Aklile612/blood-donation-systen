package handlers

import "github.com/gin-gonic/gin"

func RegisterBloodBankHandler(c *gin.Context){
	var req struct{
		UserID      string `json:"user_id" binding:"required"`
		Name        string `json:"name" binding:"required"`
		Location     string `json:"location" binding:"required"`
		ContactInfo string `json:"contact_info"`
	}

	err:= c.ShouldBindBodyWithJSON(&req)
	if err != nil{
		
	}

}