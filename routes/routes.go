package routes

import (
	"github.com/gin-gonic/gin"

	"noc-dashboard-api/controllers"
	"noc-dashboard-api/middleware"
)

func SetupRoutes(r *gin.Engine) {

	r.POST("/login", controllers.Login)

	api := r.Group("/")

	api.Use(middleware.JWTAuth())

	{
		api.GET("/devices", controllers.GetDevices)
		api.GET("/devices/:id", controllers.GetDevice)
		api.POST("/devices", controllers.CreateDevice)
		api.PUT("/devices/:id", controllers.UpdateDevice)
		api.DELETE("/devices/:id", controllers.DeleteDevice)
	}

}
