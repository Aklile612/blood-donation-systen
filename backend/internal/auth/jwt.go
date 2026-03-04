package auth

import (
	"blood-donation-backend/internal/config"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = config.LoadJWTSecret()

type CustomClaims struct {
	Email    string `json:"email"`
	Fullname string `json:"full_name"`
	jwt.RegisteredClaims
	HasuraClaims map[string]interface{} `json:"https://hasura.io/jwt/claims"`
}

func GenerateJWT(UserID, role, workplaceID, email, fullName string) (string, error) {
	claims := CustomClaims{
		Email:    email,
		Fullname: fullName,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   UserID,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
		},
		HasuraClaims: map[string]interface{}{
			"x-hasura-user-id":      UserID,
			"x-hasura-default-role": role,
			"x-hasura-allowed-roles": []string{
				role,
			},
		},
	}

	if (role == "staff" || role == "blood_bank_staff" || role == "hospital_staff") && workplaceID != "" {
		claims.HasuraClaims["x-hasura-workplace-id"] = workplaceID
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func ValidateJWT(tokenStr string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
