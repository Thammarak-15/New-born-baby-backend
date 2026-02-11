package cache

import (
	"fmt"
	"time"

	configEnv "new-born-baby-backend/config/env"

	"github.com/patcharp/golib/cache"
	"github.com/spf13/viper"
)

var caching cache.Redis

func InitCaching() error {
	caching = cache.NewWithCfg(cache.Config{
		Host:     configEnv.GetCfg().Cache.CacheHost,
		Port:     configEnv.GetCfg().Cache.CachePort,
		Password: configEnv.GetCfg().Cache.CachePassword,
		Db:       configEnv.GetCfg().Cache.CacheStore,
	})

	if err := caching.Ping(); err != nil {
		fmt.Println("err caching ping : ", err)
		return err
	}

	fmt.Println("Connecting to redis cache", viper.GetString("cache.host"))
	return nil
}

func CachingCtx() *cache.Redis {
	return &caching
}

type CacheData struct {
	Username string `json:"username"`
	Count    int64  `json:"count"`
}

func SetCache(key string, c CacheData) error {
	if err := caching.Set(key, c, 5*time.Minute); err != nil {
		fmt.Println("error set redis : ", err)
		return err
	}
	return nil
}

func SetCacheData(key string, val interface{}, duration time.Duration) error {
	if err := caching.Set(key, val, duration); err != nil {
		fmt.Println("error set redis : ", err)
		return err
	}
	return nil
}

func GetCache(key string, c *CacheData) error {
	if err := caching.Get(key, c); err != nil {
		fmt.Println("error get redis : ", err)
		return err
	}
	return nil
}

func GetCacheData(key string, val interface{}) error {
	if err := caching.Get(key, val); err != nil {
		fmt.Println("error get redis : ", err)
		return err
	}
	return nil
}

func DelCache(key string) error {
	if err := caching.Del(key); err != nil {
		fmt.Println("error del redis : ", err)
		return err
	}
	return nil
}

func TTLCache(key string) (time.Duration, error) {
	return caching.Client.TTL(key).Result()
}
