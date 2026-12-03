package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	service_mocks "github.com/tranvantuan81/bookmark-management/internal/service/mocks"
)

func TestShortenLink_CreateShortenLink(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		requestBody  string
		setupMockSvc func(ctx context.Context) *service_mocks.ShortenURL

		expectedStatus   int
		expectedResponse string
	}{
		{
			name:        "normal case",
			requestBody: `{"url":"https://example.com","exp":3600}`,
			setupMockSvc: func(ctx context.Context) *service_mocks.ShortenURL {
				mockSvc := service_mocks.NewShortenURL(t)
				mockSvc.On("CreateShortenLink", ctx, "https://example.com", int64(3600)).Return("abc1234", nil)
				return mockSvc
			},
			expectedStatus:   http.StatusOK,
			expectedResponse: `{"code":"abc1234","message":"Shortened link created successfully"}`,
		},
		{
			name:        "invalid json",
			requestBody: `{`,
			setupMockSvc: func(ctx context.Context) *service_mocks.ShortenURL {
				return service_mocks.NewShortenURL(t)
			},
			expectedStatus:   http.StatusBadRequest,
			expectedResponse: `{"error":"Invalid input"}`,
		},
		{
			name:        "invalid url",
			requestBody: `{"url":"not-a-url","exp":3600}`,
			setupMockSvc: func(ctx context.Context) *service_mocks.ShortenURL {
				return service_mocks.NewShortenURL(t)
			},
			expectedStatus:   http.StatusBadRequest,
			expectedResponse: `{"error":"Invalid input"}`,
		},
		{
			name:        "exp out of range",
			requestBody: `{"url":"https://example.com","exp":604801}`,
			setupMockSvc: func(ctx context.Context) *service_mocks.ShortenURL {
				return service_mocks.NewShortenURL(t)
			},
			expectedStatus:   http.StatusBadRequest,
			expectedResponse: `{"error":"Invalid input"}`,
		},
		{
			name:        "service error",
			requestBody: `{"url":"https://example.com","exp":3600}`,
			setupMockSvc: func(ctx context.Context) *service_mocks.ShortenURL {
				mockSvc := service_mocks.NewShortenURL(t)
				mockSvc.On("CreateShortenLink", ctx, "https://example.com", int64(3600)).Return("", errors.New("something went wrong"))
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
			ginCtx.Request = httptest.NewRequest(http.MethodPost, "/v1/links/shorten", strings.NewReader(tc.requestBody))
			ginCtx.Request.Header.Set("Content-Type", "application/json")
			mockSvc := tc.setupMockSvc(ginCtx.Request.Context())

			shortenHandler := NewShortenLink(mockSvc)
			shortenHandler.CreateShortenLink(ginCtx)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedResponse, rec.Body.String())
		})
	}
}
