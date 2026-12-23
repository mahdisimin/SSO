package code

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestRedisStore_Get(t *testing.T) {

	t.Helper()
	client := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	},
	)
	t.Cleanup(func() { client.Close() })
	redisIns := NewRedisStore(client)

	if err := client.Ping(redisIns.Ctx).Err(); err != nil {
		t.Skip("Redis is not available : ", err)
	}

	newCode, errCode := NewCode("1234", "ABCD", "/test", "openID", "test", time.Now().Add(time.Second*2))
	if errCode != nil {
		t.Fatal(errCode.Error())
	}
	keyCode := "1234ABCD"
	if err := redisIns.Create(keyCode, newCode); err != nil {
		t.Fatal(err.Error())
	}
	oldCode, errGet := redisIns.Consume(keyCode)
	if errGet != nil {
		t.Fatal(errGet.Error())
	}
	if *oldCode != *newCode {
		t.Fatal("oldCode != newCode")
	}

	_, err := redisIns.Consume("NotExistKeyCode")
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			fmt.Println(err.Error())
			t.Fatal("errCode != ErrNotFound")
		}
	}
	time.Sleep(time.Second * 2)

	_, errGet2 := redisIns.Consume(keyCode)
	fmt.Println(errGet2)
	if errGet2 == nil {
		t.Fatal("code suppose to be expired b")
	}

}
