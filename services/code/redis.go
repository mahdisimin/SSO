package code

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	Client *redis.Client
	Ctx    context.Context
}

func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{
		Client: client,
		Ctx:    context.Background(),
	}
}

func (s *RedisStore) Create(key string, code *Code) error {
	codeJson, errMarshal := json.Marshal(code)
	if errMarshal != nil {
		return errMarshal
	}
	RedisKey := addPrefix(key)
	if err := s.Client.Set(s.Ctx, RedisKey, codeJson, time.Until(code.ExpiredAt)).Err(); err != nil {
		return err
	}
	return nil
}

func (s *RedisStore) Consume(code string) (*Code, error) {
	var codeStruct Code
	RedisKey := addPrefix(code)
	codStr, errGet := s.Client.GetDel(s.Ctx, RedisKey).Result()
	if errGet != nil {
		if errGet == redis.Nil {
			return nil, ErrNotFound
		}
		return nil, errGet
	}
	errUnmarshal := json.Unmarshal([]byte(codStr), &codeStruct)
	if errUnmarshal != nil {
		return nil, errUnmarshal
	}
	return &codeStruct, nil

}

func addPrefix(key string) string {
	return "sso:code:" + key
}
