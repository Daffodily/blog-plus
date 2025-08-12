package utils

import (
	"time"

	"github.com/dgrijalva/jwt-go"
)

type JWTClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.StandardClaims
}

type JWTUtil interface {
	GenerateToken(userID uint, username string) (string, error)
	ValidateToken(tokenString string) (*JWTClaims, error)
}

type jwtUtil struct {
	secret  string
	expires int
}

func NewJWTUtil(secret string, expires int) JWTUtil {
	return &jwtUtil{
		secret:  secret,
		expires: expires,
	}
}

func (j *jwtUtil) GenerateToken(userID uint, username string) (string, error) {
	claims := JWTClaims{
		UserID:   userID,
		Username: username,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(time.Second * time.Duration(j.expires)).Unix(),
			Issuer:    "blog-plus",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(j.secret))
}

func (j *jwtUtil) ValidateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(j.secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, err
}
