package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"noc-dashboard-api/services"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

var authService = services.NewAuthService()

func Login(c *gin.Context) {

	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request",
		})
		return
	}

	user, token, err := authService.Login(
		req.Username,
		req.Password,
	)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"id":       user.ID,
			"fullname": user.Fullname,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}
