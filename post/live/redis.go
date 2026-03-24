package main

import (
	"sync"

	"github.com/go-redis/redis"
)

var (
	client    *redis.Client
	redisOnce sync.Once
)

func GetRedisClient() *redis.Client {
	redisOnce.Do(func() {
		client = redis.NewClient(
			&redis.Options{
				Addr: "localhost:6379",
				DB:   0,
			})
		if err := client.Ping().Err(); err != nil {
			panic(err)
		}
	})
	return client
}
