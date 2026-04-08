package app

import (
	paymenthttp "payment-service/transport/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(handler *paymenthttp.Handler) *gin.Engine {
	r := gin.Default()
	r.POST("/payments", handler.CreatePayment)
	r.GET("/payments/:order_id", handler.GetPayment)
	return r
}
