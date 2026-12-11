package queue

import (
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

// RedisOpt converts the shared REDIS_URL into Asynq's connection options.
func RedisOpt(rawURL string) (asynq.RedisClientOpt, error) {
	u, err := redis.ParseURL(rawURL)
	if err != nil {
		return asynq.RedisClientOpt{}, err
	}
	return asynq.RedisClientOpt{
		Addr:      u.Addr,
		Username:  u.Username,
		Password:  u.Password,
		DB:        u.DB,
		TLSConfig: u.TLSConfig,
	}, nil
}
