package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/orders/application"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/orders/domain"
	riderapplication "github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/application"
)

type OrderHandler struct {
	orderService *application.OrderService
	riderService *riderapplication.RiderService
}

func NewOrderHandler(
	orderService *application.OrderService,
	riderService *riderapplication.RiderService,
) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
		riderService: riderService,
	}
}

type createOrderRequest struct {
	PickupAddressID   *uuid.UUID `json:"pickup_address_id"`
	DeliveryAddressID *uuid.UUID `json:"delivery_address_id"`
	Notes             *string    `json:"notes"`
}

type updateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type orderResponse struct {
	ID                uuid.UUID  `json:"id"`
	CustomerID        uuid.UUID  `json:"customer_id"`
	PickupAddressID   *uuid.UUID `json:"pickup_address_id"`
	DeliveryAddressID *uuid.UUID `json:"delivery_address_id"`
	RiderID           *uuid.UUID `json:"rider_id"`
	Status            string     `json:"status"`
	Notes             *string    `json:"notes"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type assignOrderRequest struct {
	RiderID uuid.UUID `json:"rider_id" binding:"required"`
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	customerID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	var req createOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if req.PickupAddressID == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "pickup_address_id is required",
		})
		return
	}

	if req.DeliveryAddressID == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "delivery_address_id is required",
		})
		return
	}

	order, err := h.orderService.CreateOrder(
		c.Request.Context(),
		customerID,
		req.PickupAddressID,
		req.DeliveryAddressID,
		req.Notes,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, toOrderResponse(order))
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

func toOrderResponse(order domain.Order) orderResponse {
	return orderResponse{
		ID:                order.ID,
		CustomerID:        order.CustomerID,
		PickupAddressID:   order.PickupAddressID,
		DeliveryAddressID: order.DeliveryAddressID,
		RiderID:           order.RiderID,
		Status:            order.Status,
		Notes:             order.Notes,
		CreatedAt:         order.CreatedAt,
		UpdatedAt:         order.UpdatedAt,
	}
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	customerID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid order id",
		})
		return
	}

	order, err := h.orderService.GetOrder(
		c.Request.Context(),
		customerID,
		orderID,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "order not found",
		})
		return
	}

	c.JSON(http.StatusOK, toOrderResponse(order))
}

func (h *OrderHandler) ListOrders(c *gin.Context) {
	customerID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	orders, err := h.orderService.ListOrders(
		c.Request.Context(),
		customerID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := make([]orderResponse, 0, len(orders))

	for _, order := range orders {
		response = append(response, toOrderResponse(order))
	}

	c.JSON(http.StatusOK, response)
}

func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	customerID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid order id",
		})
		return
	}

	var req updateOrderStatusRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	err = h.orderService.UpdateOrderStatus(
		c.Request.Context(),
		customerID,
		orderID,
		req.Status,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "order status updated successfully",
		"status":  req.Status,
	})
}

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	customerID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid order id",
		})
		return
	}

	if err := h.orderService.CancelOrder(
		c.Request.Context(),
		customerID,
		orderID,
	); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "order not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "order cancelled successfully",
	})
}

func (h *OrderHandler) AssignOrderToRider(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid order id",
		})
		return
	}

	var req assignOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	err = h.orderService.AssignOrderToRider(
		c.Request.Context(),
		orderID,
		req.RiderID,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "order assigned to rider successfully",
		"order_id": orderID,
		"rider_id": req.RiderID,
		"status":   domain.OrderStatusAssigned,
	})
}

func (h *OrderHandler) ListRiderOrders(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	riderID, err := h.riderService.GetRiderID(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	orders, err := h.orderService.ListOrdersByRider(
		c.Request.Context(),
		riderID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := make([]orderResponse, 0, len(orders))

	for _, order := range orders {
		response = append(response, toOrderResponse(order))
	}

	c.JSON(http.StatusOK, response)
}

func (h *OrderHandler) UpdateRiderOrderStatus(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	riderID, err := h.riderService.GetRiderID(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid order id",
		})
		return
	}

	var request updateOrderStatusRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := h.orderService.UpdateRiderOrderStatus(
		c.Request.Context(),
		riderID,
		orderID,
		request.Status,
	); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "rider order status updated successfully",
		"order_id": orderID,
		"rider_id": riderID,
		"status":   request.Status,
	})
}
