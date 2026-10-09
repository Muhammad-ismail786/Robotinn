package ws

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	ordersapplication "github.com/muhammad-ismail786/robotinn/backend/internal/modules/orders/application"
	ridersapplication "github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/application"
	trackingapplication "github.com/muhammad-ismail786/robotinn/backend/internal/modules/tracking/application"
)

type LocationHandler struct {
	hub             *Hub
	riderService    *ridersapplication.RiderService
	locationService *trackingapplication.LocationService
	orderService    *ordersapplication.OrderService
}

type riderLocationMessage struct {
	Type      string  `json:"type"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func NewLocationHandler(
	hub *Hub,
	riderService *ridersapplication.RiderService,
	locationService *trackingapplication.LocationService,
	orderService *ordersapplication.OrderService,
) *LocationHandler {
	return &LocationHandler{
		hub:             hub,
		riderService:    riderService,
		locationService: locationService,
		orderService:    orderService,
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Connect handles rider WebSocket connections.
func (h *LocationHandler) Connect(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "user not authenticated",
		})
		return
	}

	userIDString, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id",
		})
		return
	}

	userUUID, err := uuid.Parse(userIDString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id",
		})
		return
	}

	riderID, err := h.riderService.GetRiderID(
		c.Request.Context(),
		userUUID,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "rider not found",
		})
		return
	}

	log.Println("WebSocket rider:", riderID)

	orders, err := h.orderService.ListOrdersByRider(
		c.Request.Context(),
		riderID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get rider orders",
		})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("WebSocket upgrade failed:", err)
		return
	}
	defer conn.Close()

	// Rider ko apne tamam active order rooms mein register karo.
	activeOrderIDs := make([]string, 0)

	for _, order := range orders {
		if order.Status != "assigned" &&
			order.Status != "picked_up" &&
			order.Status != "on_the_way" {
			continue
		}

		roomID := order.ID.String()
		h.hub.AddClient(roomID, conn)
		activeOrderIDs = append(activeOrderIDs, roomID)

		log.Println("Rider joined order room:", roomID)
	}

	defer func() {
		for _, roomID := range activeOrderIDs {
			h.hub.RemoveClient(roomID, conn)
		}
	}()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Println("Rider WebSocket connection closed:", err)
			break
		}

		var location riderLocationMessage
		if err := json.Unmarshal(message, &location); err != nil {
			log.Println("invalid location message:", err)
			continue
		}

		if location.Type != "rider_location" {
			continue
		}

		if location.Latitude < -90 || location.Latitude > 90 ||
			location.Longitude < -180 || location.Longitude > 180 {
			log.Println("invalid latitude or longitude")
			continue
		}

		err = h.locationService.UpdateRiderLocation(
			c.Request.Context(),
			riderID,
			location.Latitude,
			location.Longitude,
		)
		if err != nil {
			log.Println("failed to update rider location:", err)
			continue
		}

		log.Println(
			"Rider location updated successfully:",
			location.Latitude,
			location.Longitude,
		)

		// Har active order ke room mein location broadcast karo.
		for _, order := range orders {
			if order.Status != "assigned" &&
				order.Status != "picked_up" &&
				order.Status != "on_the_way" {
				continue
			}

			payload, err := json.Marshal(gin.H{
				"type":      "rider_location",
				"order_id":  order.ID.String(),
				"rider_id":  riderID.String(),
				"latitude":  location.Latitude,
				"longitude": location.Longitude,
			})
			if err != nil {
				log.Println("failed to encode location:", err)
				continue
			}

			h.hub.Broadcast(order.ID.String(), payload)
		}
	}
}

// ConnectCustomer allows a customer to receive updates for their own active order.
func (h *LocationHandler) ConnectCustomer(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "user not authenticated",
		})
		return
	}

	userIDString, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id",
		})
		return
	}

	customerID, err := uuid.Parse(userIDString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id",
		})
		return
	}

	orderID, err := uuid.Parse(c.Query("order_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "valid order_id is required",
		})
		return
	}

	// GetOrder repository customer_id aur order_id dono verify karta hai.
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

	if order.Status != "assigned" &&
		order.Status != "picked_up" &&
		order.Status != "on_the_way" {
		c.JSON(http.StatusConflict, gin.H{
			"error": "order is not actively trackable",
		})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("Customer WebSocket upgrade failed:", err)
		return
	}
	defer conn.Close()

	roomID := order.ID.String()
	h.hub.AddClient(roomID, conn)
	defer h.hub.RemoveClient(roomID, conn)

	log.Println("Customer joined order room:", roomID)

	// Connection open rakho aur disconnect detect karo.
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			log.Println("Customer WebSocket disconnected:", err)
			break
		}
	}
}
