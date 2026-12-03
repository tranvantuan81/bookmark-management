package integration_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tranvantuan81/bookmark-management/internal/api"
	redisPkg "github.com/tranvantuan81/bookmark-management/pkg/redis"
)

func TestShortenURLEndpoint(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name             string
		setupTestRequest func() (*httptest.ResponseRecorder, *http.Request)

		expectedStatus   int
		expectedResponse string
	}{
		{
			name: "normal case",
			setupTestRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				body := strings.NewReader(`{"url":"https://example.com","exp":3600}`)
				req := httptest.NewRequest(http.MethodPost, "/v1/links/shorten", body)
				req.Header.Set("Content-Type", "application/json")
				return httptest.NewRecorder(), req
			},
			expectedStatus:   http.StatusOK,
			expectedResponse: `{"code":"`,
		},
		{
			name: "invalid input",
			setupTestRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				body := strings.NewReader(`{"url":"abc","exp":3600}`)
				req := httptest.NewRequest(http.MethodPost, "/v1/links/shorten", body)
				req.Header.Set("Content-Type", "application/json")
				return httptest.NewRecorder(), req
			},
			expectedStatus:   http.StatusBadRequest,
			expectedResponse: `{"error":"Invalid input"}`,
		},
		{
			name: "wrong endpoint",
			setupTestRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				req := httptest.NewRequest(http.MethodPost, "/v1/links/shorten123", nil)
				return httptest.NewRecorder(), req
			},
			expectedStatus:   http.StatusNotFound,
			expectedResponse: ``,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg, _ := api.NewConfig()

			testAPIEngine := api.NewEngine(cfg, redisPkg.InitMockRedis(t))
			rec, req := tc.setupTestRequest()
			testAPIEngine.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), tc.expectedResponse)
		})
	}
}

func TestShortenURLEndpoint_StoresURL(t *testing.T) {
	t.Parallel()

	cfg, _ := api.NewConfig()
	redisClient := redisPkg.InitMockRedis(t)
	testAPIEngine := api.NewEngine(cfg, redisClient)

	req := httptest.NewRequest(http.MethodPost, "/v1/links/shorten", strings.NewReader(`{"url":"https://example.com","exp":3600}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	testAPIEngine.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp struct {
		Code string `json:"code"`
	}
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Len(t, resp.Code, 7)

	stored, err := redisClient.Get(t.Context(), resp.Code).Result()
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com", stored)
}
