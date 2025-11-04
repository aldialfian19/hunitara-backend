package controllers

import (
	"hunitara-backend/models"
	"hunitara-backend/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UnitController struct {
	service *services.UnitService
}

func NewUnitController(service *services.UnitService) *UnitController {
	return &UnitController{service: service}
}

// GetAllUnits handles GET /api/units
func (c *UnitController) GetAllUnits(ctx *gin.Context) {
	area := ctx.Query("area")
	tower := ctx.Query("tower")
	status := ctx.Query("status")

	units, err := c.service.GetAllUnits(area, tower, status)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, models.ErrorResponse(
			"Failed to retrieve units",
			err.Error(),
		))
		return
	}

	ctx.JSON(http.StatusOK, models.SuccessResponse(units))
}

// GetUnitByID handles GET /api/units/:id
func (c *UnitController) GetUnitByID(ctx *gin.Context) {
	id := ctx.Param("id")

	unit, err := c.service.GetUnitByID(id)
	if err != nil {
		if err.Error() == "unit not found" {
			ctx.JSON(http.StatusNotFound, models.ErrorResponse("Unit not found"))
			return
		}
		ctx.JSON(http.StatusInternalServerError, models.ErrorResponse(
			"Failed to retrieve unit",
			err.Error(),
		))
		return
	}

	ctx.JSON(http.StatusOK, models.SuccessResponse(unit))
}

// UpdateUnitStatus handles PUT /api/units/:id/status
func (c *UnitController) UpdateUnitStatus(ctx *gin.Context) {
	id := ctx.Param("id")

	var req models.UpdateStatusRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse(
			"Invalid request body",
			err.Error(),
		))
		return
	}

	unit, err := c.service.UpdateUnitStatus(id, req)
	if err != nil {
		if err.Error() == "unit not found" {
			ctx.JSON(http.StatusNotFound, models.ErrorResponse("Unit not found"))
			return
		}
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse(
			"Failed to update status",
			err.Error(),
		))
		return
	}

	ctx.JSON(http.StatusOK, models.SuccessResponse(unit, "Status berhasil diupdate"))
}

// SaveResident handles PUT /api/units/:id/residents/:slot
func (c *UnitController) SaveResident(ctx *gin.Context) {
	id := ctx.Param("id")
	slotStr := ctx.Param("slot")

	slot, err := strconv.Atoi(slotStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse("Invalid slot parameter"))
		return
	}

	var req models.ResidentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse(
			"Invalid request body",
			err.Error(),
		))
		return
	}

	unit, err := c.service.SaveResident(id, slot, req)
	if err != nil {
		if err.Error() == "unit not found" {
			ctx.JSON(http.StatusNotFound, models.ErrorResponse("Unit not found"))
			return
		}
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse(
			"Failed to save resident",
			err.Error(),
		))
		return
	}

	ctx.JSON(http.StatusOK, models.SuccessResponse(unit, "Penghuni berhasil disimpan"))
}

// DeleteResident handles DELETE /api/units/:id/residents/:slot
func (c *UnitController) DeleteResident(ctx *gin.Context) {
	id := ctx.Param("id")
	slotStr := ctx.Param("slot")

	slot, err := strconv.Atoi(slotStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse("Invalid slot parameter"))
		return
	}

	unit, err := c.service.DeleteResident(id, slot)
	if err != nil {
		if err.Error() == "unit not found" {
			ctx.JSON(http.StatusNotFound, models.ErrorResponse("Unit not found"))
			return
		}
		if err.Error() == "resident not found in this slot" {
			ctx.JSON(http.StatusNotFound, models.ErrorResponse("Resident not found in this slot"))
			return
		}
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse(
			"Failed to delete resident",
			err.Error(),
		))
		return
	}

	ctx.JSON(http.StatusOK, models.SuccessResponse(unit, "Penghuni berhasil dihapus"))
}