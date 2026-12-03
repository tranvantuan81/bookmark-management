package service

import (
	"context"

	"github.com/tranvantuan81/bookmark-management/internal/repository"
)

//go:generate mockery --name=HealthCheck --filename healthcheck.go --outpkg service_mocks
type HealthCheck interface {
	// Check returns the current health status of the service.
	Check(ctx context.Context) (Response, error)
}

type healthCheck struct {
	serviceName string
	instanceID  string
	r           repository.Ping
}

type Response struct {
	Message     string `json:"message"`
	ServiceName string `json:"service_name"`
	InstanceID  string `json:"instance_id"`
}

// NewHealthCheck creates a health check service for the specified service and instance.
func NewHealthCheck(serviceName, instanceID string, r repository.Ping) HealthCheck {
	return &healthCheck{
		serviceName: serviceName,
		instanceID:  instanceID,
		r:           r,
	}
}

// Check returns an OK response containing the service and instance identifiers.
func (h *healthCheck) Check(ctx context.Context) (Response, error) {

	err := h.r.Ping(ctx)
	if err != nil {
		return Response{}, err
	}

	return Response{
		Message:     "OK",
		ServiceName: h.serviceName,
		InstanceID:  h.instanceID,
	}, nil
}
