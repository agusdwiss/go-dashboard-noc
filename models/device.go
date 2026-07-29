package models

import "time"

type Device struct {
	ID            uint     `gorm:"primaryKey"`
	Hostname      string   `json:"hostname"`
	IPAddress     string   `json:"ip_address"`
	Vendor        string   `json:"vendor"`
	Model         string   `json:"model"`
	DeviceType    string   `json:"device_type"`
	Location      string   `json:"location"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
	SNMPCommunity string   `json:"snmp_community"`
	SNMPVersion   string   `json:"snmp_version"`
	Status        string   `json:"status"`
	Description   string   `json:"description"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
