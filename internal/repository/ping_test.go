package repository

import (
	"context"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	redisPkg "github.com/tranvantuan81/bookmark-management/pkg/redis"
)

func TestPing_Ping(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		setupMock func(ctx context.Context) *redis.Client

		expectedError error
		verifyFunc    func(ctx context.Context, r *redis.Client)
	}{
		{
			name: "normal case",
			setupMock: func(ctx context.Context) *redis.Client {
				return redisPkg.InitMockRedis(t)
			},
			expectedError: nil,
			verifyFunc: func(ctx context.Context, r *redis.Client) {
				err := r.Ping(ctx).Err()
				assert.NoError(t, err)
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			mock := tc.setupMock(ctx)
			testRepo := NewPing(mock)

			err := testRepo.Ping(ctx)

			assert.ErrorIs(t, err, tc.expectedError)
			if tc.verifyFunc != nil {
				tc.verifyFunc(ctx, mock)
			}
		})
	}
}
