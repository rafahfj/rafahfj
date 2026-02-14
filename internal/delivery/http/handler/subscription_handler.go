package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/rafahfj/laundryku-backend/internal/delivery/http/middleware"
	"github.com/rafahfj/laundryku-backend/internal/usecase"
	"github.com/rafahfj/laundryku-backend/pkg/response"
)

type SubscriptionHandler struct {
	subscriptionUsecase *usecase.SubscriptionUsecase
}

func NewSubscriptionHandler(subscriptionUsecase *usecase.SubscriptionUsecase) *SubscriptionHandler {
	return &SubscriptionHandler{subscriptionUsecase: subscriptionUsecase}
}

func (h *SubscriptionHandler) GetPlans(c *gin.Context) {
	result, err := h.subscriptionUsecase.GetPlans(c.Request.Context())
	if err != nil {
		response.InternalError(c, "Failed to get plans")
		return
	}

	response.Success(c, result)
}

func (h *SubscriptionHandler) GetStatus(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)

	result, err := h.subscriptionUsecase.GetSubscriptionStatus(c.Request.Context(), tenantID)
	if err != nil {
		response.InternalError(c, "Failed to get subscription status")
		return
	}

	response.Success(c, result)
}

func (h *SubscriptionHandler) VerifyPurchase(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)

	var req usecase.VerifyPurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body")
		return
	}

	result, err := h.subscriptionUsecase.VerifyPurchase(c.Request.Context(), tenantID, &req)
	if err != nil {
		if err.Error() == "purchase token already used" {
			response.Conflict(c, err.Error())
			return
		}
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, result)
}

func (h *SubscriptionHandler) GetUsage(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)

	result, err := h.subscriptionUsecase.GetSubscriptionStatus(c.Request.Context(), tenantID)
	if err != nil {
		response.InternalError(c, "Failed to get usage")
		return
	}

	response.Success(c, gin.H{
		"period": result.StartedAt.Format("2006-01"),
		"orders": gin.H{
			"used":       result.Usage.OrdersThisMonth,
			"limit":      result.Usage.MaxOrders,
			"is_limited": result.Usage.MaxOrders != nil,
		},
		"exports": gin.H{
			"used":       result.Usage.ExportsThisMonth,
			"limit":      result.Usage.MaxExports,
			"is_limited": result.Usage.MaxExports != nil,
		},
	})
}
