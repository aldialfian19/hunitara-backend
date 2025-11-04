package models

import (
	"time"
)

type Resident struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UnitID      string    `gorm:"type:varchar(50);not null;index:idx_residents_unit_id" json:"unitId"`
	SlotIndex   int       `gorm:"not null;check:slot_index IN (0, 1, 2)" json:"slotIndex"`
	Email       string    `gorm:"type:varchar(255);not null" json:"email"`
	Name        string    `gorm:"type:varchar(255);not null" json:"name"`
	Phone       *string   `gorm:"type:varchar(20)" json:"phone"`
	NIP         *string   `gorm:"type:varchar(50)" json:"nip"`
	Instansi    *string   `gorm:"type:varchar(255)" json:"instansi"`
	CheckInDate time.Time `gorm:"type:date;not null" json:"checkInDate"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// ResidentResponse is the API response format
type ResidentResponse struct {
	Email       string  `json:"email"`
	Name        string  `json:"name"`
	Phone       *string `json:"phone"`
	NIP         *string `json:"nip"`
	Instansi    *string `json:"instansi"`
	CheckInDate string  `json:"checkInDate"`
}

// ResidentRequest for creating/updating residents
type ResidentRequest struct {
	Email       string  `json:"email" binding:"required,email,max=255"`
	Name        string  `json:"name" binding:"required,min=3,max=255"`
	Phone       *string `json:"phone" binding:"omitempty,numeric,min=10,max=15"`
	NIP         *string `json:"nip" binding:"omitempty,numeric,max=50"`
	Instansi    *string `json:"instansi" binding:"omitempty,max=255"`
	CheckInDate string  `json:"checkInDate" binding:"required"`
}

// ToResponse converts Resident to ResidentResponse
func (r *Resident) ToResponse() ResidentResponse {
	return ResidentResponse{
		Email:       r.Email,
		Name:        r.Name,
		Phone:       r.Phone,
		NIP:         r.NIP,
		Instansi:    r.Instansi,
		CheckInDate: r.CheckInDate.Format("2006-01-02"),
	}
}

// TableName specifies the table name
func (Resident) TableName() string {
	return "residents"
}