package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/rafahfj/laundryku-backend/internal/usecase"
	"github.com/rafahfj/laundryku-backend/pkg/response"
)

type OrderHandler struct {
	orderUsecase *usecase.OrderUsecase
}

func NewOrderHandler(orderUsecase *usecase.OrderUsecase) *OrderHandler {
	return &OrderHandler{orderUsecase: orderUsecase}
}

func (h *OrderHandler) TrackOrder(c *gin.Context) {
	trackingCode := c.Query("code")
	phone := c.Query("phone")

	if trackingCode == "" || phone == "" {
		response.BadRequest(c, "Tracking code and phone are required")
		return
	}

	result, err := h.orderUsecase.GetPublicOrderTracking(c.Request.Context(), trackingCode, phone)
	if err != nil {
		response.NotFound(c, "Order not found")
		return
	}

	response.Success(c, result)
}

func (h *OrderHandler) GetTenantByCode(c *gin.Context) {
	trackingCode := c.Query("code")

	if trackingCode == "" {
		response.BadRequest(c, "Tracking code is required")
		return
	}

	result, err := h.orderUsecase.GetTenantByTrackingCode(c.Request.Context(), trackingCode)
	if err != nil {
		response.NotFound(c, "Order not found")
		return
	}

	response.Success(c, result)
}
