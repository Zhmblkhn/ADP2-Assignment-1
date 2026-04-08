package app

import (
	orderhttp "order-service/transport/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(handler *orderhttp.Handler) *gin.Engine {
	r := gin.Default()
	r.POST("/orders", handler.CreateOrder)
	r.GET("/orders2/customer/:customer_id", handler.GetOrdersByCustomerID)
	r.GET("/orders/:id", handler.GetOrder)
	r.PATCH("/orders/:id/cancel", handler.CancelOrder)

	return r
}
