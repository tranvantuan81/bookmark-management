package repository

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	redisPkg "github.com/tranvantuan81/bookmark-management/pkg/redis"
)

func TestUrlStorage_StoreURL(t *testing.T) {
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
				res, err := r.Get(ctx, "abcxyz").Result()
				assert.NoError(t, err)
				assert.Equal(t, "https://example.com", res)
				ttl, err := r.TTL(ctx, "abcxyz").Result()
				assert.NoError(t, err)
				assert.Equal(t, 3600*time.Second, ttl)
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			mock := tc.setupMock(ctx)
			testRepo := NewURLStorage(mock)

			err := testRepo.StoreURL(ctx, "abcxyz", "https://example.com", 3600)

			assert.ErrorIs(t, err, tc.expectedError)
			if tc.verifyFunc != nil {
				tc.verifyFunc(ctx, mock)
			}
		})
	}
}

func TestUrlStorage_StoreURL_RedisError(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	mock := redisPkg.InitMockRedis(t)
	testRepo := NewURLStorage(mock)
	assert.NoError(t, mock.Close())

	err := testRepo.StoreURL(ctx, "abcxyz", "https://example.com", 3600)

	assert.Error(t, err)
}

func TestUrlStorage_GetURL(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		setupMock func(ctx context.Context) *redis.Client

		expectedError error
		expectedRes   string
	}{
		{
			name: "normal case",
			setupMock: func(ctx context.Context) *redis.Client {
				r := redisPkg.InitMockRedis(t)
				assert.NoError(t, r.Set(ctx, "abcxyz", "https://example.com", 0).Err())
				return r
			},
			expectedRes: "https://example.com",
		},
		{
			name: "key not found",
			setupMock: func(ctx context.Context) *redis.Client {
				return redisPkg.InitMockRedis(t)
			},
			expectedError: redis.Nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			testRepo := NewURLStorage(tc.setupMock(ctx))

			res, err := testRepo.GetURL(ctx, "abcxyz")

			assert.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expectedRes, res)
		})
	}
}

func TestUrlStorage_Exists(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		setupMock func(ctx context.Context) *redis.Client

		expectedErr bool
		expectedRes bool
	}{
		{
			name: "key exists",
			setupMock: func(ctx context.Context) *redis.Client {
				r := redisPkg.InitMockRedis(t)
				assert.NoError(t, r.Set(ctx, "abcxyz", "https://example.com", 0).Err())
				return r
			},
			expectedRes: true,
		},
		{
			name: "key not found",
			setupMock: func(ctx context.Context) *redis.Client {
				return redisPkg.InitMockRedis(t)
			},
			expectedRes: false,
		},
		{
			name: "redis error",
			setupMock: func(ctx context.Context) *redis.Client {
				r := redisPkg.InitMockRedis(t)
				assert.NoError(t, r.Close())
				return r
			},
			expectedErr: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			testRepo := NewURLStorage(tc.setupMock(ctx))

			res, err := testRepo.Exists(ctx, "abcxyz")

			assert.Equal(t, tc.expectedErr, err != nil)
			assert.Equal(t, tc.expectedRes, res)
		})
	}
}
