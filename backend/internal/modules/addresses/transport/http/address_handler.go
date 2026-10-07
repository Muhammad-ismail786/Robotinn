package http

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/addresses/application"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/addresses/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/addresses/ports"
)

type AddressHandler struct {
	addressService *application.AddressService
}

func NewAddressHandler(
	addressService *application.AddressService,
) *AddressHandler {
	return &AddressHandler{
		addressService: addressService,
	}
}

type addressRequest struct {
	Label       *string  `json:"label"`
	AddressLine string   `json:"address_line"`
	City        string   `json:"city"`
	Area        *string  `json:"area"`
	Latitude    *float64 `json:"latitude"`
	Longitude   *float64 `json:"longitude"`
	IsDefault   bool     `json:"is_default"`
}

type addressResponse struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Label       *string   `json:"label"`
	AddressLine string    `json:"address_line"`
	City        string    `json:"city"`
	Area        *string   `json:"area"`
	Latitude    *float64  `json:"latitude"`
	Longitude   *float64  `json:"longitude"`
	IsDefault   bool      `json:"is_default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (h *AddressHandler) CreateAddress(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	var req addressRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if req.AddressLine == "" || req.City == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "address_line and city are required",
		})
		return
	}

	address, err := h.addressService.CreateAddress(
		c.Request.Context(),
		userID,
		req.Label,
		req.AddressLine,
		req.City,
		req.Area,
		req.Latitude,
		req.Longitude,
		req.IsDefault,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, toAddressResponse(address))
}

func (h *AddressHandler) GetAddress(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	addressID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid address id",
		})
		return
	}

	address, err := h.addressService.GetAddress(
		c.Request.Context(),
		userID,
		addressID,
	)
	if err != nil {
		if errors.Is(err, ports.ErrAddressNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "address not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, toAddressResponse(address))
}

func (h *AddressHandler) ListAddresses(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	addresses, err := h.addressService.ListAddresses(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := make([]addressResponse, 0, len(addresses))

	for _, address := range addresses {
		response = append(response, toAddressResponse(address))
	}

	c.JSON(http.StatusOK, response)
}

func (h *AddressHandler) UpdateAddress(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	addressID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid address id",
		})
		return
	}

	var req addressRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if req.AddressLine == "" || req.City == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "address_line and city are required",
		})
		return
	}

	address, err := h.addressService.UpdateAddress(
		c.Request.Context(),
		userID,
		addressID,
		req.Label,
		req.AddressLine,
		req.City,
		req.Area,
		req.Latitude,
		req.Longitude,
		req.IsDefault,
	)
	if err != nil {
		if errors.Is(err, ports.ErrAddressNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "address not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, toAddressResponse(address))
}

func (h *AddressHandler) DeleteAddress(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	addressID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid address id",
		})
		return
	}

	if err := h.addressService.DeleteAddress(
		c.Request.Context(),
		userID,
		addressID,
	); err != nil {
		if errors.Is(err, ports.ErrAddressNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "address not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.Status(http.StatusNoContent)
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

func toAddressResponse(address domain.Address) addressResponse {
	return addressResponse{
		ID:          address.ID,
		UserID:      address.UserID,
		Label:       address.Label,
		AddressLine: address.AddressLine,
		City:        address.City,
		Area:        address.Area,
		Latitude:    address.Latitude,
		Longitude:   address.Longitude,
		IsDefault:   address.IsDefault,
		CreatedAt:   address.CreatedAt,
		UpdatedAt:   address.UpdatedAt,
	}
}

func parseOptionalFloat(value string) (*float64, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}
