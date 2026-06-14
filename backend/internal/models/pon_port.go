package models

type PONPort struct {
	BaseModel
	OLTID       uint      `gorm:"index;uniqueIndex:idx_olt_pon;not null" json:"olt_id"`
	OLTDevice   OLTDevice `gorm:"foreignKey:OLTID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"olt_device"`
	PONName     string    `gorm:"type:varchar(100);index;uniqueIndex:idx_olt_pon;not null" json:"pon_name"`
	Description string    `gorm:"type:text" json:"description"`
}
