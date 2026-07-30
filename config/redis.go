package config

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

func InitRedis() *redis.Client {
	address := viper.GetString("redis.address")
	pass := viper.GetString("redis.password")
	db := viper.GetInt("redis.db")

	rdb := redis.NewClient(&redis.Options{
		Addr:     address,
		Password: pass,
		DB:       db,
	})

	_, err := rdb.Ping(context.Background()).Result()

	if err != nil {
		log.Fatalln("Gagal koneksi ke redis", err)
	}

	log.Println("Koneksi ke redis berhasil")
	return rdb
}

func InvalidateRedisCache(redis *redis.Client, ctx context.Context, prefix string) error {
	if redis == nil {
		return errors.New("Redis client kosong")
	}

	keys, err := redis.Keys(ctx, prefix).Result()
	if err != nil {
		return fmt.Errorf("Gagal mendapatkan key cache dari prefix %s, error %s", prefix, err)
	}

	if len(keys) == 0 {
		return nil
	}

	_, errDelete := redis.Del(ctx, keys...).Result()

	if errDelete != nil {
		return fmt.Errorf("Gagal menghapus key cache dari prefix %s, error %s", prefix, err)
	}

	return nil
}
