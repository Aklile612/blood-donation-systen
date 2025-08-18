package donor

import (
	"blood-donation-backend/internal/graphql/donor"
	"blood-donation-backend/internal/services"
	// "fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetEligibilityHandler(c *gin.Context){
	donerID:= c.GetString("userID")
	role:= c.GetString("role")
	authHeader:= c.GetHeader("Authorization")

	if role != "donor"{
		c.JSON(http.StatusForbidden,gin.H{"error":"only doners can check their eligibility"})
		return
	}
	tokenParts := strings.Split(authHeader, " ")
	if len(tokenParts) != 2 || strings.ToLower(tokenParts[0]) != "bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
		return
	}
	token := tokenParts[1]
	// fmt.Println("Token:", token)
	// fmt.Println("DonorID:", donerID)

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