package services

import (
	"hunitara-backend/models"
	"hunitara-backend/repositories"
	"errors"
	"time"
)

type UnitService struct {
	repo *repositories.UnitRepository
}

func NewUnitService(repo *repositories.UnitRepository) *UnitService {
	return &UnitService{repo: repo}
}

// GetAllUnits retrieves all units with filters
func (s *UnitService) GetAllUnits(area, tower, status string) ([]models.UnitResponse, error) {
	units, err := s.repo.GetAll(area, tower, status)
	if err != nil {
		return nil, err
	}

	responses := make([]models.UnitResponse, len(units))
	for i, unit := range units {
		responses[i] = unit.ToResponse()
	}

	return responses, nil
}

// GetUnitByID retrieves a single unit by ID
func (s *UnitService) GetUnitByID(id string) (*models.UnitResponse, error) {
	unit, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	response := unit.ToResponse()
	return &response, nil
}

// UpdateUnitStatus updates the status of a unit
func (s *UnitService) UpdateUnitStatus(id string, req models.UpdateStatusRequest) (*models.UnitResponse, error) {
	// Validate status
	validStatuses := map[string]bool{
		"available":   true,
		"occupied":    true,
		"maintenance": true,
	}

	if !validStatuses[req.Status] {
		return nil, errors.New("invalid status value")
	}

	unit, err := s.repo.UpdateStatus(id, req.Status)
	if err != nil {
		return nil, err
	}

	response := unit.ToResponse()
	return &response, nil
}

// SaveResident saves or updates a resident in a slot
func (s *UnitService) SaveResident(unitID string, slotIndex int, req models.ResidentRequest) (*models.UnitResponse, error) {
	// Validate slot index
	if slotIndex < 0 || slotIndex > 2 {
		return nil, errors.New("slot index must be 0, 1, or 2")
	}

	// Parse check-in date
	checkInDate, err := time.Parse("2006-01-02", req.CheckInDate)
	if err != nil {
		return nil, errors.New("invalid checkInDate format, use YYYY-MM-DD")
	}

	// Create resident model
	resident := &models.Resident{
		Email:       req.Email,
		Name:        req.Name,
		Phone:       req.Phone,
		NIP:         req.NIP,
		Instansi:    req.Instansi,
		CheckInDate: checkInDate,
	}

	unit, err := s.repo.SaveResident(unitID, slotIndex, resident)
	if err != nil {
		return nil, err
	}

	response := unit.ToResponse()
	return &response, nil
}

// DeleteResident removes a resident from a slot
func (s *UnitService) DeleteResident(unitID string, slotIndex int) (*models.UnitResponse, error) {
	// Validate slot index
	if slotIndex < 0 || slotIndex > 2 {
		return nil, errors.New("slot index must be 0, 1, or 2")
	}

	unit, err := s.repo.DeleteResident(unitID, slotIndex)
	if err != nil {
		return nil, err
	}

	response := unit.ToResponse()
	return &response, nil
}