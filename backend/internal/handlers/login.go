package handlers

import "github.com/gin-gonic/gin"

type LoginRequest struct{
	Email string  `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct{

	Token  string `json:"token"`
	Error string `json:"error,omitempty"`
}
func LoginDonerHandler(c *gin.Context){

}