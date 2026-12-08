package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tranvantuan81/bookmark-management/internal/service"
)

// HealthCheck defines the interface for the health check HTTP handler.
type HealthCheck interface {
	// Check handles health check HTTP requests.
	Check(c *gin.Context)
}

type healthCheck struct {
	svc service.HealthCheck
}

// NewHealthCheck creates a health check HTTP handler.
func NewHealthCheck(svc service.HealthCheck) HealthCheck {
	return &healthCheck{
		svc: svc,
	}
}

// Check responds with the service health status.
// @Summary      Check health for service
// @Description  Check health for service
// @Tags health check
// @Produce      application/json
// @Success      200  {object}  map[string]string "message"
// @Failure      500  {object}  string "Internal server error"
// @Router       /health-check [get]
func (h *healthCheck) Check(c *gin.Context) {
	result, err := h.svc.Check(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, service.Response{
		Message:     result.Message,
		ServiceName: result.ServiceName,
		InstanceID:  result.InstanceID,
	})
}
