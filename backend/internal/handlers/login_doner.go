package handlers

import (
	"blood-donation-backend/internal/auth"
	"blood-donation-backend/internal/graphql"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct{
	Email string  `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct{

	Token  string `json:"token"`
	Error string `json:"error,omitempty"`
}
func LoginDonerHandler(c *gin.Context){
	var req LoginRequest
	err:=c.ShouldBindBodyWithJSON(&req)
	if err!= nil{
		c.JSON(http.StatusBadRequest,gin.H{"Error":"error Binding json"})
		return
	}
	user,err:=graphql.GetUserByEmail(req.Email)
	if err!=nil{
		c.JSON(http.StatusUnauthorized,gin.H{"error":"Invalid email or password"})
		return
	}
	if user.ID == ""{
		c.JSON(http.StatusUnauthorized,gin.H{"error":"no user found"})
		return
	}
	if user.Role != "donor"{
		c.JSON(http.StatusForbidden,gin.H{"error":"only donors can log in"})
		return
	}
	if !auth.CheckPassword(req.Password,user.PasswordHash){
		c.JSON(http.StatusUnauthorized,gin.H{"error":"invalid password"})
		return
	}

	donor,err:=graphql.GetDonorByID(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch donor profile"})
		return
	}
	if donor.ID == "" {
    c.JSON(http.StatusNotFound, gin.H{"error": "Donor profile not found"})
    return
	}
	token,err:= auth.GenerateJWT(user.ID,user.Role,"",user.Email,user.FullName)
	if err!= nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"error creating token"})
		return
	}
	c.JSON(http.StatusOK,gin.H{"message":"user successfully logged in","token":token,"user":user,"doner":donor})

}