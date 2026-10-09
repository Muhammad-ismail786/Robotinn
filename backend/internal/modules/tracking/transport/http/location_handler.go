package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	ridersapplication "github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/application"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/tracking/application"
)

type LocationHandler struct {
	locationService *application.LocationService
	riderService    *ridersapplication.RiderService
}

func NewLocationHandler(
	locationService *application.LocationService,
	riderService *ridersapplication.RiderService,
) *LocationHandler {
	return &LocationHandler{
		locationService: locationService,
		riderService:    riderService,
	}
}

type updateRiderLocationRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (h *LocationHandler) UpdateRiderLocation(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "user not authenticated",
		})
		return
	}

	userIDString, ok := userIDValue.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id",
		})
		return
	}

	userID, err := uuid.Parse(userIDString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id",
		})
		return
	}

	riderID, err := h.riderService.GetRiderID(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "rider not found",
		})
		return
	}

	var req updateRiderLocationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	err = h.locationService.UpdateRiderLocation(
		c.Request.Context(),
		riderID,
		req.Latitude,
		req.Longitude,
	)
	if err != nil {
		switch err.Error() {
		case "invalid latitude", "invalid longitude":
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "rider location updated successfully",
	})
}
