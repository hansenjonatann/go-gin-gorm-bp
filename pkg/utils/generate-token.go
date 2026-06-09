package utils

import (
	"fmt"
	"nama_proyek/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret  = []byte(config.GetEnv("JWT_SECRET", ""))





type JWTClaims struct {
	UserId string `json:"user_id"`

	jwt.RegisteredClaims
}

func GenerateToken(userID string) (string, error) {
	claims := JWTClaims{
		UserId: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func VerifyJWT(tokenString string) (*JWTClaims, error) {

	token, err := jwt.ParseWithClaims(
		tokenString,
		&JWTClaims{},
		func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JWTClaims)

	fmt.Println(claims)

	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}