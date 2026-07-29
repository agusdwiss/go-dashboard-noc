package main

import (
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"noc-dashboard-api/config"
	"noc-dashboard-api/middleware"
	"noc-dashboard-api/routes"
)

func main() {

	godotenv.Load()

	config.ConnectDB()

	r := gin.Default()
	r.Use(cors.New(middleware.CorsConfig()))

	routes.SetupRoutes(r)

	r.Run(":" + os.Getenv("APP_PORT"))
}
