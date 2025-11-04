package repositories

import (
	"hunitara-backend/models"
	"errors"

	"gorm.io/gorm"
)

type UnitRepository struct {
	db *gorm.DB
}

func NewUnitRepository(db *gorm.DB) *UnitRepository {
	return &UnitRepository{db: db}
}

// GetAll retrieves all units with optional filters
func (r *UnitRepository) GetAll(area, tower, status string) ([]models.Unit, error) {
	var units []models.Unit
	query := r.db.Preload("Residents")

	if area != "" {
		query = query.Where("area = ?", area)
	}
	if tower != "" {
		query = query.Where("tower = ?", tower)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Order("id ASC").Find(&units).Error; err != nil {
		return nil, err
	}

	return units, nil
}

// GetByID retrieves a unit by ID
func (r *UnitRepository) GetByID(id string) (*models.Unit, error) {
	var unit models.Unit
	if err := r.db.Preload("Residents").First(&unit, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("unit not found")
		}
		return nil, err
	}
	return &unit, nil
}

// UpdateStatus updates the status of a unit
func (r *UnitRepository) UpdateStatus(id, status string) (*models.Unit, error) {
	var unit models.Unit
	if err := r.db.First(&unit, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("unit not found")
		}
		return nil, err
	}

	unit.Status = status
	if err := r.db.Save(&unit).Error; err != nil {
		return nil, err
	}

	// Reload with residents
	if err := r.db.Preload("Residents").First(&unit, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &unit, nil
}

// SaveResident saves or updates a resident in a specific slot
func (r *UnitRepository) SaveResident(unitID string, slotIndex int, resident *models.Resident) (*models.Unit, error) {
	// Start transaction
	tx := r.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Check if unit exists
	var unit models.Unit
	if err := tx.First(&unit, "id = ?", unitID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("unit not found")
		}
		return nil, err
	}

	// Delete existing resident in this slot if exists
	if err := tx.Where("unit_id = ? AND slot_index = ?", unitID, slotIndex).Delete(&models.Resident{}).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Create new resident
	resident.UnitID = unitID
	resident.SlotIndex = slotIndex
	if err := tx.Create(resident).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Auto-update status to occupied if not maintenance
	if unit.Status != "maintenance" {
		unit.Status = "occupied"
		if err := tx.Save(&unit).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Reload unit with all residents
	if err := r.db.Preload("Residents").First(&unit, "id = ?", unitID).Error; err != nil {
		return nil, err
	}

	return &unit, nil
}

// DeleteResident removes a resident from a specific slot
func (r *UnitRepository) DeleteResident(unitID string, slotIndex int) (*models.Unit, error) {
	// Start transaction
	tx := r.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Check if unit exists
	var unit models.Unit
	if err := tx.First(&unit, "id = ?", unitID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("unit not found")
		}
		return nil, err
	}

	// Delete resident from slot
	result := tx.Where("unit_id = ? AND slot_index = ?", unitID, slotIndex).Delete(&models.Resident{})
	if result.Error != nil {
		tx.Rollback()
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		tx.Rollback()
		return nil, errors.New("resident not found in this slot")
	}

	// Check remaining residents count
	var remainingCount int64
	if err := tx.Model(&models.Resident{}).Where("unit_id = ?", unitID).Count(&remainingCount).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Auto-update status to available if no residents and not maintenance
	if remainingCount == 0 && unit.Status != "maintenance" {
		unit.Status = "available"
		if err := tx.Save(&unit).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Reload unit with remaining residents
	if err := r.db.Preload("Residents").First(&unit, "id = ?", unitID).Error; err != nil {
		return nil, err
	}

	return &unit, nil
}