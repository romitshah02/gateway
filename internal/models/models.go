package models

import "gorm.io/gorm"

type Route struct {
	gorm.Model
	Name        string
	Method      string `gorm:"notnull"`
	Path        string `gorm:"notnull"`
	Enabled     bool   `gorm:"default:true"`
	UpstreamURL string `gorm:"notnull" json:"upstream_url"`
	GroupID     uint   `gorm:"notnull" json:"group_id"`
	Group       Group  `gorm:"foreignKey:GroupID"`
}

type Group struct {
	gorm.Model
	Name        string `gorm:"notnull;unique"`
	Description string
}
