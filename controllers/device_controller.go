package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"noc-dashboard-api/models"
	"noc-dashboard-api/services"
)

func GetDevices(c *gin.Context) {

	devices, err := services.GetDevices()

	if err != nil {
		c.JSON(500, gin.H{"message": err.Error()})
		return
	}

	c.JSON(200, devices)
}

func GetDevice(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	device, err := services.GetDevice(uint(id))

	if err != nil {
		c.JSON(404, gin.H{"message": "Device not found"})
		return
	}

	c.JSON(200, device)
}

func CreateDevice(c *gin.Context) {

	var device models.Device

	if err := c.ShouldBindJSON(&device); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	if err := services.CreateDevice(&device); err != nil {

		c.JSON(500, gin.H{
			"message": err.Error(),
		})

		return
	}

	c.JSON(201, device)
}

func UpdateDevice(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	device, err := services.GetDevice(uint(id))

	if err != nil {
		c.JSON(404, gin.H{"message": "Device not found"})
		return
	}

	if err := c.ShouldBindJSON(device); err != nil {

		c.JSON(400, gin.H{
			"message": err.Error(),
		})

		return
	}

	services.UpdateDevice(device)

	c.JSON(200, device)
}

func DeleteDevice(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	services.DeleteDevice(uint(id))

	c.JSON(200, gin.H{
		"message": "Deleted",
	})
}
