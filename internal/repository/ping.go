package repository

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// Ping defines the interface for checking the connectivity to a Redis server.
//
//go:generate mockery --name=Ping --filename ping.go --outpkg urlstorage_repo_mocks
type Ping interface {
	Ping(ctx context.Context) error
}

type ping struct {
	c *redis.Client
}

// NewPing creates a new instance of the Ping implementation using the provided Redis client.
func NewPing(c *redis.Client) Ping {
	return &ping{
		c: c,
	}
}

// Ping checks the connectivity to the Redis server by sending a PING command.
func (p *ping) Ping(ctx context.Context) error {
	return p.c.Ping(ctx).Err()
}
