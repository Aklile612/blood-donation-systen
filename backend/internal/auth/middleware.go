package auth

import (
	"blood-donation-backend/internal/config"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)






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

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}
		userID := claims.HasuraClaims["x-hasura-user-id"].(string)
		role := claims.HasuraClaims["x-hasura-default-role"].(string)
		workplaceID, _ := claims.HasuraClaims["x-hasura-workplace-id"].(string)
		// Set claims in context for downstream handlers
		c.Set("userID", userID)
		c.Set("role", role)
		c.Set("workplaceID",workplaceID)
		c.Set("email", claims.Email)
		c.Set("fullName", claims.Fullname)

		c.Next()
	}
}