package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tranvantuan81/bookmark-management/internal/repository"
	repository_mocks "github.com/tranvantuan81/bookmark-management/internal/repository/mocks"
	redisPkg "github.com/tranvantuan81/bookmark-management/pkg/redis"
)

func TestHealthCheck_Check(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string

		setupMock func(ctx context.Context) repository.Ping

		expectedRes Response
		expectedErr error
	}{
		{
			name: "test case 1",
			setupMock: func(ctx context.Context) repository.Ping {
				return repository.NewPing(redisPkg.InitMockRedis(t))
			},
			expectedRes: Response{
				Message:     "OK",
				ServiceName: "bookmark_service",
				InstanceID:  "xxx",
			},
		},
		{
			name: "ping error",
			setupMock: func(ctx context.Context) repository.Ping {
				mockRepo := repository_mocks.NewPing(t)
				mockRepo.On("Ping", ctx).Return(errors.New("redis down"))
				return mockRepo
			},
			expectedErr: errors.New("redis down"),
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			appName := "bookmark_service"
			instanceID := "xxx"

			pingRepo := tc.setupMock(ctx)
			svc := NewHealthCheck(appName, instanceID, pingRepo)

			result, err := svc.Check(ctx)

			if tc.expectedErr != nil {
				assert.EqualError(t, err, tc.expectedErr.Error())
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tc.expectedRes, result)

		})
	}
}
