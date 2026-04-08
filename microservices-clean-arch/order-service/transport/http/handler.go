package http

import (
	"errors"
	"net/http"
	"order-service/usecase"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	orderUsecase *usecase.OrderUsecase
}

func NewHandler(orderUsecase *usecase.OrderUsecase) *Handler {
	return &Handler{orderUsecase: orderUsecase}
}

type createOrderRequest struct {
	CustomerID string `json:"customer_id" binding:"required"`
	ItemName   string `json:"item_name" binding:"required"`
	Amount     int64  `json:"amount" binding:"required"`
}

func (h *Handler) CreateOrder(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.orderUsecase.CreateOrder(c.Request.Context(), usecase.CreateOrderInput{
		CustomerID: req.CustomerID,
		ItemName:   req.ItemName,
		Amount:     req.Amount,
	})
	if err != nil {
		if errors.Is(err, usecase.ErrPaymentUnavailable) {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": err.Error(),
				"order": order,
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, order)
}

func (h *Handler) GetOrder(c *gin.Context) {
	order, err := h.orderUsecase.GetOrder(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, usecase.ErrOrderNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, order)
}

func (h *Handler) CancelOrder(c *gin.Context) {
	order, err := h.orderUsecase.CancelOrder(c.Request.Context(), c.Param("id"))
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrOrderNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrPaidOrderNoCancel), errors.Is(err, usecase.ErrOnlyPendingCancel):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, order)
}

func (h *Handler) GetOrdersByCustomerID(c *gin.Context) {
	customerID := c.Param("customer_id")
	if customerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "customer_id is required",
		})
		return
	}

	orders, err := h.orderUsecase.GetOrdersByCustomerID(c.Request.Context(), customerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch orders",
		})
		return
	}

	if len(orders) == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"message":     "no orders found for this customer",
			"customer_id": customerID,
			"orders":      []interface{}{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "orders found",
		"customer_id": customerID,
		"count":       len(orders),
		"orders":      orders,
	})
}
