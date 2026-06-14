package models

import "time"

type OLTDevice struct {
	BaseModel
	Name              string    `gorm:"type:varchar(255);index;not null" json:"name"`
	Vendor            string    `gorm:"type:varchar(100);not null" json:"vendor"`
	IPAddress         string    `gorm:"type:varchar(50);index;not null" json:"ip_address"`
	Port              int       `gorm:"not null" json:"port"`
	Username          string    `gorm:"type:varchar(255);not null" json:"username"`
	PasswordEncrypted string    `gorm:"type:text;not null" json:"-"`
	Description       string    `gorm:"type:text" json:"description"`
	IsActive          bool      `gorm:"default:true" json:"is_active"`
	LastConnectedAt   time.Time `json:"last_connected_at"`
	PONPorts          []PONPort `gorm:"foreignKey:OLTID" json:"pon_ports,omitempty"`
}
