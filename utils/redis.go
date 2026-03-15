package utils

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	redisInstance *redis.Client
	once          sync.Once
	redisErr      error
	redisContext  context.Context

)

func SetRedisContext(ctx context.Context) {
	redisContext = ctx
}

func GetCachedRedis() (*redis.Client, error) {

	if redisContext == nil {
		redisErr = fmt.Errorf("redis context is not set. Please set it using SetRedisContext before calling GetCachedRedis")
		return nil, redisErr
	}
	once.Do(func() {
		redisInstance, redisErr = newRedisClient()
	})
	return redisInstance, redisErr
}

func newRedisClient() (*redis.Client, error) {
	// 初始化 Redis 客户端
	client := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Redis 服务器地址
		Password: "",               // Redis 密码（如果没有设置密码，则为空）
		DB:       0,                // 默认数据库
	})

	// 测试连接
	_, err := client.Ping(redisContext).Result()
	if err != nil {
		redisErr = fmt.Errorf("无法连接到 Redis: %v", err)
		return nil, redisErr
	}
	return client, nil
}

func CloseRedis() error {
	if redisInstance != nil {
		return redisInstance.Close()
	}
	return nil
}

func GetDataFromRedis(key string) (string, error) {
	client, err := GetCachedRedis()
	if err != nil {
		return "", err
	}
	val, err := client.Get(redisContext, key).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("key does not exist")
	} else if err != nil {
		return "", err
	}
	return val, nil
}

func SetDataToRedis(key string, value string) error {
	client, err := GetCachedRedis()
	if err != nil {
		return err
	}
	err = client.Set(redisContext, key, value, 20*time.Second).Err()
	if err != nil {
		return err
	}
	return nil
}

func DeleteDataFromRedis(key string) error {
	client, err := GetCachedRedis()
	if err != nil {
		return err
	}
	err = client.Del(redisContext, key).Err()
	if err != nil {
		return err
	}
	return nil
}
func KeyExistsInRedis(key string) (bool, error) {
	client, err := GetCachedRedis()
	if err != nil {
		return false, err
	}
	exists, err := client.Exists(redisContext, key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}
