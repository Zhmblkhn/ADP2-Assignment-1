package http

import (
	"errors"
	"net/http"
	"payment-service/usecase"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	paymentUsecase *usecase.PaymentUsecase
}

func NewHandler(paymentUsecase *usecase.PaymentUsecase) *Handler {
	return &Handler{paymentUsecase: paymentUsecase}
}

type createPaymentRequest struct {
	OrderID string `json:"order_id" binding:"required"`
	Amount  int64  `json:"amount" binding:"required"`
}

func (h *Handler) CreatePayment(c *gin.Context) {
	var req createPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payment, err := h.paymentUsecase.CreatePayment(c.Request.Context(), usecase.CreatePaymentInput{
		OrderID: req.OrderID,
		Amount:  req.Amount,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, payment)
}

func (h *Handler) GetPayment(c *gin.Context) {
	payment, err := h.paymentUsecase.GetPaymentByOrderID(c.Request.Context(), c.Param("order_id"))
	if err != nil {
		if errors.Is(err, usecase.ErrPaymentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, payment)
}
