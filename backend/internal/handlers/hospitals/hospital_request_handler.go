package hospitals

import (
	"blood-donation-backend/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)



type RequestBloodInput struct {
	BloodType string `json:"blood_type" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required"`
}

func RequestBloodHandler(c *gin.Context){

	role := c.GetString("role")
	hospitalID := c.GetString("workplaceID")
	token := c.GetHeader("Authorization")


	if role != "hospital_staff"{
		c.JSON(http.StatusForbidden,gin.H{"error":"only hospital staff can request blood"})
		return
	}

	var input RequestBloodInput

	err := c.ShouldBindJSON(&input)
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
		return
	}

	result,err := services.ProcessBloodRequest(hospitalID,input.BloodType,input.Quantity,token)

	if err != nil {
		c.JSON(http.StatusInternalServerError,gin.H{"error":err.Error()})
		return
	}

	c.JSON(http.StatusOK,result)

}