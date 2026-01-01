package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("my-secret-key")

// Generate Access token
func GenerateAccessToken(userId uint) (string, error) {
	claims := jwt.MapClaims{
        "user_id":userId,
        "exp":time.Now().Add(time.Minute *15).Unix(),
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtSecret)
    
}


//Generate Refresh token
func GenerateRefreshToken(userId uint) (string,error){
    claims := jwt.MapClaims{
        "user_id":userId,
        "exp":time.Now().Add(7 * 24 * time.Hour).Unix(),
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtSecret)
}


//Validate token
func ValidateToken(tokenString string) (*jwt.Token,error){
    return jwt.Parse(tokenString, func (token *jwt.Token) (any,error){
        return jwtSecret,nil
    })
}

