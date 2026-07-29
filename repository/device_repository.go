package repository

import (
	"noc-dashboard-api/config"
	"noc-dashboard-api/models"
)

func GetDevices() ([]models.Device, error) {

	var devices []models.Device

	err := config.DB.Find(&devices).Error

	return devices, err
}

func GetDevice(id uint) (*models.Device, error) {

	var device models.Device

	err := config.DB.First(&device, id).Error

	return &device, err
}

func CreateDevice(device *models.Device) error {

	return config.DB.Create(device).Error
}

func UpdateDevice(device *models.Device) error {

	return config.DB.Save(device).Error
}

func DeleteDevice(id uint) error {

	return config.DB.Delete(&models.Device{}, id).Error
}
