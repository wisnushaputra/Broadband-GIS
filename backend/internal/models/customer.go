package models

import "time"

type Customer struct {
	BaseModel
	CustomerID      string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"customer_id"`
	Name            string    `gorm:"type:varchar(255);index;not null" json:"name"`
	Address         string    `gorm:"type:text" json:"address"`
	Latitude        float64   `json:"latitude"`
	Longitude       float64   `json:"longitude"`
	
	// Networking links
	OLTID           uint      `gorm:"index;uniqueIndex:idx_customer_onu;not null" json:"olt_id"`
	OLTDevice       OLTDevice `gorm:"foreignKey:OLTID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"olt_device"`
	PONID           uint      `gorm:"index;uniqueIndex:idx_customer_onu;not null" json:"pon_id"`
	PONPort         PONPort   `gorm:"foreignKey:PONID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"pon_port"`
	
	ONUID           string    `gorm:"type:varchar(50);uniqueIndex:idx_customer_onu;not null" json:"onu_id"`
	ONUSerialNumber string    `gorm:"type:varchar(100);index" json:"onu_serial_number"`
	Notes           string    `gorm:"type:text" json:"notes"`

	// Realtime fields (populated via JOIN)
	Status          string     `gorm:"->;type:varchar(50)" json:"status"`
	SignalRx        float64    `gorm:"->;type:double" json:"signal_rx"`
	SignalTx        float64    `gorm:"->;type:double" json:"signal_tx"`
	LastSeenAt      *time.Time `gorm:"->" json:"last_seen_at"`
}
