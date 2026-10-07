package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/application"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/domain"
)

type RiderHandler struct {
	riderService *application.RiderService
}

func NewRiderHandler(riderService *application.RiderService) *RiderHandler {
	return &RiderHandler{
		riderService: riderService,
	}
}

type createRiderRequest struct {
	VehicleType   *string `json:"vehicle_type"`
	VehicleNumber *string `json:"vehicle_number"`
}

type updateRiderRequest struct {
	VehicleType   *string `json:"vehicle_type"`
	VehicleNumber *string `json:"vehicle_number"`
	Status        string  `json:"status"`
}
type updateRiderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type riderResponse struct {
	ID            uuid.UUID `json:"id"`
	UserID        uuid.UUID `json:"user_id"`
	VehicleType   *string   `json:"vehicle_type"`
	VehicleNumber *string   `json:"vehicle_number"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (h *RiderHandler) CreateRider(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	var req createRiderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	rider, err := h.riderService.CreateRider(
		c.Request.Context(),
		userID,
		req.VehicleType,
		req.VehicleNumber,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create rider",
		})
		return
	}

	c.JSON(http.StatusCreated, toRiderResponse(rider))
}

func (h *RiderHandler) GetRider(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	rider, err := h.riderService.GetRider(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "rider not found",
		})
		return
	}

	c.JSON(http.StatusOK, toRiderResponse(rider))
}

func (h *RiderHandler) UpdateRider(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	var req updateRiderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	rider, err := h.riderService.GetRider(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "rider not found",
		})
		return
	}

	if req.VehicleType != nil {
		rider.VehicleType = req.VehicleType
	}

	if req.VehicleNumber != nil {
		rider.VehicleNumber = req.VehicleNumber
	}

	if req.Status != "" {
		rider.Status = req.Status
	}

	rider.UpdatedAt = time.Now()

	updatedRider, err := h.riderService.UpdateRider(c.Request.Context(), rider)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, toRiderResponse(updatedRider))
}

func getUserID(c *gin.Context) (uuid.UUID, error) {
	value, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil, errors.New("user id not found")
	}

	userIDString, ok := value.(string)
	if !ok {
		return uuid.Nil, errors.New("invalid user id type")
	}

	return uuid.Parse(userIDString)
}

func toRiderResponse(rider domain.Rider) riderResponse {
	return riderResponse{
		ID:            rider.ID,
		UserID:        rider.UserID,
		VehicleType:   rider.VehicleType,
		VehicleNumber: rider.VehicleNumber,
		Status:        rider.Status,
		CreatedAt:     rider.CreatedAt,
		UpdatedAt:     rider.UpdatedAt,
	}
}

func (h *RiderHandler) UpdateRiderStatus(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var req updateRiderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	rider, err := h.riderService.UpdateRiderStatus(
		c.Request.Context(),
		userID,
		req.Status,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, toRiderResponse(rider))
}
