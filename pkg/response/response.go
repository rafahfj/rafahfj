package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Status  string      `json:"status"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	Code    string      `json:"code,omitempty"`
}

type ErrorDetail struct {
	Status          string      `json:"status"`
	Code            string      `json:"code"`
	Message         string      `json:"message"`
	UpgradeRequired bool        `json:"upgrade_required,omitempty"`
	CurrentPlan     string      `json:"current_plan,omitempty"`
	LimitType       string      `json:"limit_type,omitempty"`
	CurrentUsage    int         `json:"current_usage,omitempty"`
	MaxAllowed      int         `json:"max_allowed,omitempty"`
	Details         interface{} `json:"details,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Status: "success",
		Data:   data,
	})
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Response{
		Status: "success",
		Data:   data,
	})
}

func Error(c *gin.Context, statusCode int, code, message string) {
	c.JSON(statusCode, Response{
		Status:  "error",
		Code:    code,
		Message: message,
	})
}

func ErrorWithDetails(c *gin.Context, statusCode int, detail ErrorDetail) {
	c.JSON(statusCode, detail)
}

func BadRequest(c *gin.Context, message string) {
	Error(c, http.StatusBadRequest, "BAD_REQUEST", message)
}

func Unauthorized(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, "UNAUTHORIZED", message)
}

func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, "FORBIDDEN", message)
}

func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, "NOT_FOUND", message)
}

func Conflict(c *gin.Context, message string) {
	Error(c, http.StatusConflict, "CONFLICT", message)
}

func InternalError(c *gin.Context, message string) {
	Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", message)
}

func PlanLimitReached(c *gin.Context, currentPlan, limitType string, currentUsage, maxAllowed int) {
	ErrorWithDetails(c, http.StatusForbidden, ErrorDetail{
		Status:          "error",
		Code:            "PLAN_LIMIT_REACHED",
		Message:         "Anda telah mencapai batas plan Anda. Upgrade ke PRO untuk unlimited.",
		UpgradeRequired: true,
		CurrentPlan:     currentPlan,
		LimitType:       limitType,
		CurrentUsage:    currentUsage,
		MaxAllowed:      maxAllowed,
	})
}

func FeatureNotAvailable(c *gin.Context, currentPlan, feature string) {
	ErrorWithDetails(c, http.StatusForbidden, ErrorDetail{
		Status:          "error",
		Code:            "FEATURE_NOT_AVAILABLE",
		Message:         "Fitur ini hanya tersedia untuk pengguna PRO.",
		UpgradeRequired: true,
		CurrentPlan:     currentPlan,
		Details:         map[string]string{"feature": feature},
	})
}

func RateLimited(c *gin.Context) {
	Error(c, http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak permintaan. Silakan coba lagi nanti.")
}
