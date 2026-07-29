package services

import (
	"noc-dashboard-api/models"
	"noc-dashboard-api/repository"
)

func GetDevices() ([]models.Device, error) {
	return repository.GetDevices()
}

func GetDevice(id uint) (*models.Device, error) {
	return repository.GetDevice(id)
}

func CreateDevice(device *models.Device) error {
	return repository.CreateDevice(device)
}

func UpdateDevice(device *models.Device) error {
	return repository.UpdateDevice(device)
}

func DeleteDevice(id uint) error {
	return repository.DeleteDevice(id)
}
