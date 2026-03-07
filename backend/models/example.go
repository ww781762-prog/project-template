package models

import "gorm.io/gorm"

type Example struct {
	gorm.Model
	Name        string `gorm:"type:varchar(100);not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Status      string `gorm:"type:varchar(20);default:active" json:"status"`
}

func (Example) TableName() string {
	return "examples"
}
