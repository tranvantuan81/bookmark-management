package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	urlstorage_repo_mocks "github.com/tranvantuan81/bookmark-management/internal/repository/mocks"
)

func TestShortenURL_CreateShortenLink(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		setupMockRepo func(ctx context.Context) *urlstorage_repo_mocks.URLStorage
		codeGen       func(int) (string, error)
		expectedError error
		expectedRes   string
	}{
		{
			name: "normal case",
			setupMockRepo: func(ctx context.Context) *urlstorage_repo_mocks.URLStorage {
				mockRepo := urlstorage_repo_mocks.NewURLStorage(t)
				mockRepo.On("Exists", ctx, "abc1234").Return(false, nil)
				mockRepo.On("StoreURL", ctx, "abc1234", "https://example.com", int64(3600)).Return(nil)
				return mockRepo
			},
			expectedRes: "abc1234",
		},
		{
			name: "repo error",
			setupMockRepo: func(ctx context.Context) *urlstorage_repo_mocks.URLStorage {
				mockRepo := urlstorage_repo_mocks.NewURLStorage(t)
				mockRepo.On("Exists", ctx, "abc1234").Return(false, nil)
				mockRepo.On("StoreURL", ctx, "abc1234", "https://example.com", int64(3600)).Return(errors.New("redis down"))
				return mockRepo
			},
			expectedError: errors.New("redis down"),
		},
		{
			name: "generate code error",
			setupMockRepo: func(ctx context.Context) *urlstorage_repo_mocks.URLStorage {
				return urlstorage_repo_mocks.NewURLStorage(t)
			},
			codeGen:       func(int) (string, error) { return "", errors.New("rand failed") },
			expectedError: errors.New("rand failed"),
		},
		{
			name: "code already exists then retry",
			setupMockRepo: func(ctx context.Context) *urlstorage_repo_mocks.URLStorage {
				mockRepo := urlstorage_repo_mocks.NewURLStorage(t)
				mockRepo.On("Exists", ctx, "dup0001").Return(true, nil).Once()
				mockRepo.On("Exists", ctx, "new0002").Return(false, nil).Once()
				mockRepo.On("StoreURL", ctx, "new0002", "https://example.com", int64(3600)).Return(nil)
				return mockRepo
			},
			codeGen:     seqCodeGen("dup0001", "new0002"),
			expectedRes: "new0002",
		},
		{
			name: "exists check error",
			setupMockRepo: func(ctx context.Context) *urlstorage_repo_mocks.URLStorage {
				mockRepo := urlstorage_repo_mocks.NewURLStorage(t)
				mockRepo.On("Exists", ctx, "abc1234").Return(false, errors.New("redis down"))
				return mockRepo
			},
			expectedError: errors.New("redis down"),
		},
		{
			name: "all retries collide",
			setupMockRepo: func(ctx context.Context) *urlstorage_repo_mocks.URLStorage {
				mockRepo := urlstorage_repo_mocks.NewURLStorage(t)
				mockRepo.On("Exists", ctx, "abc1234").Return(true, nil).Times(maxGenCodeRetries)
				return mockRepo
			},
			expectedError: ErrGenerateUniqueCode,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			codeGen := tc.codeGen
			if codeGen == nil {
				codeGen = func(int) (string, error) { return "abc1234", nil }
			}
			svc := &shortenURL{
				r:       tc.setupMockRepo(ctx),
				codeGen: codeGen,
			}

			res, err := svc.CreateShortenLink(ctx, "https://example.com", 3600)

			if tc.expectedError != nil {
				assert.EqualError(t, err, tc.expectedError.Error())
				assert.Empty(t, res)
				return
			}
			assert.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expectedRes, res)
		})
	}
}

func TestGenCode(t *testing.T) {
	t.Parallel()

	for _, length := range []int{0, 1, 7, 20} {
		code, err := genCode(length)
		assert.NoError(t, err)
		assert.Len(t, code, length)
		assert.Regexp(t, `^[a-zA-Z0-9]*$`, code)
	}

	a, _ := genCode(16)
	b, _ := genCode(16)
	assert.NotEqual(t, a, b)
}

// seqCodeGen returns a code generator that yields the given codes in order.
func seqCodeGen(codes ...string) func(int) (string, error) {
	i := 0
	return func(int) (string, error) {
		c := codes[i]
		i++
		return c, nil
	}
}
