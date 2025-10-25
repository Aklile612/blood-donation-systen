package handlers

import (
	"blood-donation-backend/internal/auth"
	"blood-donation-backend/internal/graphql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func StaffLoginHandler(c *gin.Context){
	var req struct{
		Email		string   `json:"email" binding:"required"`
		Password 	string	 `json:"password" binding:"required"`
	}
	err:= c.ShouldBindBodyWithJSON(&req)

	if err!= nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"invalid input"})
		return
	}

	user,err:= graphql.GetUserByEmail(req.Email)
	if err!= nil ||	user.ID == ""{
		c.JSON(http.StatusUnauthorized,gin.H{"error":"user cannot be found"})
		return
	}

	if !auth.CheckPassword(req.Password,user.PasswordHash){
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}
	workplaceID:=""
	if user.Role == "blood_bank_staff" || user.Role == "hospital_staff"{
		workPlace,err:=graphql.GetStaffWorkplace(user.ID)
		if err!= nil{
			c.JSON(http.StatusInternalServerError,gin.H{"error":"error finding workplace_id","detail":err})
			return
		}
		workplaceID=workPlace
	}

	token,err:= auth.GenerateJWT(user.ID,user.Role,workplaceID,user.Email,user.FullName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"token":        token,
		"first_login":  user.FirstLogin,
		"role":         user.Role,
		"workplace_id": workplaceID,
	})
}