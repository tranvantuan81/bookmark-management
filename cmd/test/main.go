package main

import (
	"context"
	"time"

	"github.com/tranvantuan81/bookmark-management/pkg/redis"
)

func main() {
	ctx := context.Background()

	rdb, _ := redis.NewClient("")
	rdb.Set(ctx, "key", "value", time.Hour)

	cacheRedisDB, _ := redis.NewClient("CACHE")
	cacheRedisDB.Set(ctx, "key", "value", time.Hour)

}
