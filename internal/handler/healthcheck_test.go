package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/tranvantuan81/bookmark-management/internal/service"
	service_mocks "github.com/tranvantuan81/bookmark-management/internal/service/mocks"
)

func TestHealthCheck_HealthCheck(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		setupMockSvc func(ctx context.Context) *service_mocks.HealthCheck

		expectedStatus   int
		expectedResponse string
	}{
		{
			name: "normal case",
			setupMockSvc: func(ctx context.Context) *service_mocks.HealthCheck {
				mockSvc := service_mocks.NewHealthCheck(t)
				mockSvc.On("Check", ctx).Return(service.Response{
					Message:     "OK",
					ServiceName: "bookmark_service",
					InstanceID:  "xxx",
				}, nil)
				return mockSvc
			},
			expectedStatus:   http.StatusOK,
			expectedResponse: `{"message":"OK","service_name":"bookmark_service","instance_id":"xxx"}`,
		},
		{
			name: "service error",
			setupMockSvc: func(ctx context.Context) *service_mocks.HealthCheck {
				mockSvc := service_mocks.NewHealthCheck(t)
				mockSvc.On("Check", ctx).Return(service.Response{}, errors.New("redis down"))
				return mockSvc
			},
			expectedStatus:   http.StatusInternalServerError,
			expectedResponse: `{"error":"Internal server error"}`,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			ginCtx, _ := gin.CreateTestContext(rec)
			mockSvc := tc.setupMockSvc(ginCtx)

			healthcheckHandler := NewHealthCheck(mockSvc)
			healthcheckHandler.Check(ginCtx)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedResponse, rec.Body.String())
		})
	}
}
