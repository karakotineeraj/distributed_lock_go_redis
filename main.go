package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	redisConn := redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
		Protocol: 2,
	}

	redisDB := redis.NewClient(&redisConn)

	ctx := context.Background()

	result, err := redisDB.Get(ctx, "event:124:seat:123").Result()
	if err != nil && err != redis.Nil {
		fmt.Println("Unable to get key", err)
		return
	}

	err = redisDB.SetNX(ctx, "event:124:seat:123", true, 30*time.Second).Err()
	if err != nil {
		fmt.Println("Unable to set key", err)
		return
	}

	result, err = redisDB.Get(ctx, "event:124:seat:123").Result()
	if err != nil {
		fmt.Println("Unable to get key", err)
		return
	}

	fmt.Printf("Got the value %s\n", result)
}
