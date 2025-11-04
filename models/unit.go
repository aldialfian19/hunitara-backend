package models

import (
	"time"
)

type Unit struct {
	ID         string     `gorm:"primaryKey;type:varchar(50)" json:"id"`
	UnitNumber string     `gorm:"type:varchar(10);not null" json:"unitNumber"`
	Area       string     `gorm:"type:varchar(50);not null;index:idx_units_area_tower" json:"area"`
	Tower      string     `gorm:"type:varchar(50);not null;index:idx_units_area_tower" json:"tower"`
	Status     string     `gorm:"type:varchar(20);not null;index:idx_units_status" json:"status"`
	Residents  []Resident `gorm:"foreignKey:UnitID" json:"-"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

// UnitResponse is the API response format
type UnitResponse struct {
	ID         string              `json:"id"`
	UnitNumber string              `json:"unitNumber"`
	Area       string              `json:"area"`
	Tower      string              `json:"tower"`
	Status     string              `json:"status"`
	Residents  []*ResidentResponse `json:"residents"`
	CreatedAt  time.Time           `json:"createdAt"`
	UpdatedAt  time.Time           `json:"updatedAt"`
}

// ToResponse converts Unit to UnitResponse with 3-slot resident array
func (u *Unit) ToResponse() UnitResponse {
	// Initialize 3-slot array with nil values
	residents := []*ResidentResponse{nil, nil, nil}
	
	// Fill in residents at their slot positions
	for i := range u.Residents {
		if u.Residents[i].SlotIndex >= 0 && u.Residents[i].SlotIndex <= 2 {
			residentResp := u.Residents[i].ToResponse()
			residents[u.Residents[i].SlotIndex] = &residentResp
		}
	}

	return UnitResponse{
		ID:         u.ID,
		UnitNumber: u.UnitNumber,
		Area:       u.Area,
		Tower:      u.Tower,
		Status:     u.Status,
		Residents:  residents,
		CreatedAt:  u.CreatedAt,
		UpdatedAt:  u.UpdatedAt,
	}
}

// UpdateStatusRequest for status update endpoint
type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=available occupied maintenance"`
}

// TableName specifies the table name
func (Unit) TableName() string {
	return "units"
}