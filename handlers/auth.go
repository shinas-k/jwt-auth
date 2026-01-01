package handlers

import (
	"jwt-auth/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func Login(c *gin.Context){
    userId := uint(1)
    
    accessToken,err := utils.GenerateAccessToken(userId)
    if err !=nil{
        c.JSON(http.StatusInternalServerError, gin.H{
            "Error":"Failed to generate access token",
        })
        return
    }
    
    refreshToken,err := utils.GenerateRefreshToken(userId)
    if err != nil{
        c.JSON(http.StatusInternalServerError, gin.H{
            "Error":"Failed to generate refresh token",
        })
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "access_token":accessToken,
        "refresh_token":refreshToken,
    })
}


func Refresh(c *gin.Context){
    var body struct{
        RefreshToken string `json:"refresh_token"`
    }  
    
    if err := c.ShouldBindJSON(&body); err != nil{
        c.JSON(http.StatusBadRequest, gin.H{
            "Error":"Invalid Request",
        })
        return
    }
    
    token , err := utils.ValidateToken(body.RefreshToken)
    if err != nil{
        c.JSON(http.StatusUnauthorized, gin.H{
            "Error":"Invalid refresh token",
        })
        return
    }
    
    claims := token.Claims.(jwt.MapClaims)
    userId := uint(claims["user_id"].(float64))
    
    newAccessToken,err := utils.GenerateAccessToken(userId)
    if err != nil{
        c.JSON(http.StatusInternalServerError, gin.H{
            "Error":"Error creating the new access token",
        })
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "access_token":newAccessToken,
    })
}