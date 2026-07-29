package models

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Fullname string `json:"fullname"`
	Username string `json:"username" gorm:"unique"`
	Password string `json:"password"`
	Role     string `json:"role"`
}
