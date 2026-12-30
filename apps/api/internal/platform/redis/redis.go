package redis

import (
	"time"

	goredis "github.com/redis/go-redis/v9"
)

func Connect(redisURL string) (*goredis.Client, error) {
	options, err := goredis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	options.DialTimeout = 2 * time.Second
	options.ReadTimeout = 2 * time.Second
	options.WriteTimeout = 2 * time.Second

	client := goredis.NewClient(options)

	return client, nil
}
