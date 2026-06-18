package models

import "time"

// ONURealtime stores only the latest status (no history)
type ONURealtime struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CustomerID string    `gorm:"type:varchar(100);index;uniqueIndex;not null" json:"customer_id"`
	Status     string    `gorm:"type:varchar(50);index;not null" json:"status"` // ONLINE, OFFLINE, LOS, DYING_GASP
	SignalRx   float64   `gorm:"type:double" json:"signal_rx"`
	SignalTx   float64   `gorm:"type:double" json:"signal_tx"`
	LastSeenAt time.Time `json:"last_seen_at"`
	UpdatedAt  time.Time `gorm:"index" json:"updated_at"`
}

// EventLog stores ONU status changes
type EventLog struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CustomerID string    `gorm:"type:varchar(100);index;not null" json:"customer_id"`
	OldStatus  string    `gorm:"type:varchar(50)" json:"old_status"`
	NewStatus  string    `gorm:"type:varchar(50);index;not null" json:"new_status"`
	EventType  string    `gorm:"type:varchar(100);not null" json:"event_type"`
	Message    string    `gorm:"type:text" json:"message"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}

type OLTStats struct {
	ID              uint      `json:"id"`
	Name            string    `json:"name"`
	Vendor          string    `json:"vendor"`
	IPAddress       string    `json:"ip_address"`
	Status          string    `json:"status"`
	LastConnectedAt time.Time `json:"last_connected_at"`
	TotalONU        int       `json:"total_onu"`
	Online          int       `json:"online"`
	Offline         int       `json:"offline"`
	LOS             int       `json:"los"`
	DyingGasp       int       `json:"dying_gasp"`
	OLTDisconnected int       `json:"olt_disconnected"`
}

type PONStats struct {
	ID              uint   `json:"id"`
	OLTID           uint   `json:"olt_id"`
	OLTName         string `json:"olt_name"`
	PONName         string `json:"pon_name"`
	TotalONU        int    `json:"total_onu"`
	Online          int    `json:"online"`
	Offline         int    `json:"offline"`
	LOS             int    `json:"los"`
	DyingGasp       int    `json:"dying_gasp"`
	OLTDisconnected int    `json:"olt_disconnected"`
}
