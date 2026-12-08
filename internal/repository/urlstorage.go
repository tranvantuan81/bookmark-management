package repository

import (
	"context"

	"time"

	"github.com/redis/go-redis/v9"
)

// URLStorage defines the interface for storing and retrieving URLs in a storage system.
//
//go:generate mockery --name=URLStorage --filename urlstorage.go --outpkg urlstorage_repo_mocks
type URLStorage interface {
	StoreURL(ctx context.Context, key, url string, expTime int64) error
	GetURL(ctx context.Context, key string) (string, error)
	// Exists reports whether the given key is already stored.
	Exists(ctx context.Context, key string) (bool, error)
}

type urlStorage struct {
	c *redis.Client
}

// NewURLStorage creates a new instance of the URLStorage implementation using the provided Redis client.
func NewURLStorage(c *redis.Client) URLStorage {
	return &urlStorage{
		c: c,
	}
}

// StoreURL stores the given URL in the storage system with the specified key and expiration time.
func (u *urlStorage) StoreURL(ctx context.Context, key, url string, expTime int64) error {
	return u.c.Set(ctx, key, url, time.Duration(expTime)*time.Second).Err()
}

// GetURL retrieves the URL associated with the given key from the storage system.
func (u *urlStorage) GetURL(ctx context.Context, key string) (string, error) {
	url, err := u.c.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}

	return url, nil
}

// Exists reports whether the given key is already stored in the storage system.
func (u *urlStorage) Exists(ctx context.Context, key string) (bool, error) {
	n, err := u.c.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}

	return n > 0, nil
}
