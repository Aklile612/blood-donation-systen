package auth

import (
	"blood-donation-backend/internal/config"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)




type CustomClaims struct{

	UserID   string    `json:"x-hasura-user-id"`
	Role     string    `json:"x-hasura-role"`
	WorkplaceID  string  `json:"x-hasura-workplace-id,omitempty"`
	jwt.RegisteredClaims
}

func JWTMiddleware()gin.HandlerFunc{
	return func(c *gin.Context){
		authHeader:= c.GetHeader("Authorization")

		if authHeader==""{
			c.JSON(http.StatusUnauthorized,gin.H{"error":"missing authorization header"})
			c.Abort()
			return 
		}
		parts:= strings.Split(authHeader," ")
		if len(parts)!= 2 || strings.ToLower(parts[0])!= "bearer"{
			c.JSON(http.StatusUnauthorized,gin.H{"error":"invalid authorization heaeder"})
			c.Abort()
			return 
		}
		
		tokenStr := parts[1]
		claims := &CustomClaims{}

		// Parse token
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return config.LoadJWTSecret(), nil
		})
	}
}