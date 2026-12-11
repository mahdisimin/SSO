package session

import (
	"SSO/apperr"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	Client *redis.Client
	Ctx    context.Context
}

/*
	Create(session Session) error
	Get(ID string) (Session, error)
	Delete(ID string) error
*/

var ErrExpired = apperr.NewError("expired session", apperr.KindUnauthorized, nil)

func NewRedis(client *redis.Client) *Redis {
	return &Redis{client, context.Background()}
}

func (r *Redis) Create(session Session) error {
	sessionJson, errMarshal := json.Marshal(session)
	if errMarshal != nil {
		return errMarshal
	}
	if time.Until(session.ExpiresAt) < 0 {
		return ErrExpired
	}
	RedisKey := addPrefix(session.ID)
	if err := r.Client.Set(r.Ctx, RedisKey, sessionJson, time.Until(session.ExpiresAt)).Err(); err != nil {
		return err
	}
	return nilses

}
func (r *Redis) Get(sessionID string) (Session, error) {
	RedisKey := addPrefix(sessionID)
	sessionJsn, errGet := r.Client.Get(r.Ctx, RedisKey).Result()
	if errGet != nil {
		if errors.Is(errGet, redis.Nil) {
			return Session{}, ErrNotFound
		}
		return Session{}, errGet
	}
	sessionIns := Session{}
	if err := json.Unmarshal([]byte(sessionJsn), &sessionIns); err != nil {
		return Session{}, err
	}
	return sessionIns, nil
}

func (r *Redis) Delete(sessionID string) error {
	RedisKey := addPrefix(sessionID)
	if err := r.Client.Del(r.Ctx, RedisKey).Err(); err != nil {
		return err
	}
	return nil
}

func addPrefix(key string) string {
	return "sso:session:" + key
}
