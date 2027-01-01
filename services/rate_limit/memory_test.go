package rate_limit

import (
	"errors"
	"testing"
	"time"
)

func TestLimiter_Check_MoreThanLimit(t *testing.T) {
	var limitStore Store
	limit := int64(3)
	limiter, _ := NewLimiter(limitStore, "test", limit, 5)
	for i := 0; i < 5; i++ {
		_, err := limiter.Check("1.1.1.1")
		if i == 4 && err != nil {
			t.Errorf("more tha limit , raise error is needed")
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestLimiter_Check_separateCounterForSeparateID(t *testing.T) {
	var limitStore Store
	limit := int64(3)
	limiter, _ := NewLimiter(limitStore, "test", limit, 5)
	for i := 0; i < 4; i++ {
		dec, errCheck := limiter.Check("1.1.1.1")
		_ = dec
		if errCheck != nil {
			t.Fatal(errCheck)
		}
	}
	_, err := limiter.Check("2.2.2.2")
	if errors.Is(err, ErrRateLimit) {
		t.Errorf("check methode do not separate ids from each other")
	}
}

func TestLimiter_Check_SameIDSeparateScope(t *testing.T) {
	limitStore := NewMemoryStore()
	limit := int64(3)
	limiter, _ := NewLimiter(limitStore, "test", limit, 5)
	limiter2, _ := NewLimiter(limitStore, "test2", limit, 5)
	for i := 0; i < 4; i++ {
		dec, errCheck := limiter2.Check("1.1.1.1")
		_ = dec
		if errCheck != nil {
			t.Fatal(errCheck)
		}
	}
	_, err := limiter.Check("1.1.1.1")
	if errors.Is(err, ErrRateLimit) {
		t.Errorf("check methode do not separate Scopes from each other")
	}
}

func TestLimiter_Check_NewWindow(t *testing.T) {
	current := time.Now()
	limitStore := MemoryStore{
		rateLimits: make(map[string]entry),
		now:        func() time.Time { return current },
	}
	limit := int64(3)
	limiter, _ := NewLimiter(&limitStore, "test", limit, time.Second*60)
	for i := 0; i < 4; i++ {
		dec, errCheck := limiter.Check("1.1.1.1")
		_ = dec
		if errCheck != nil {
			t.Fatal(errCheck)
		}
	}
	limitStore.now = func() time.Time { return current.Add(time.Second * 61) }
	_, err := limiter.Check("1.1.1.1")
	if errors.Is(err, ErrRateLimit) {
		t.Errorf("next window time does not reset the counter")
	}
}

func Test_NewLimiter(t *testing.T) {
	memoryStore := NewMemoryStore()
	limit := int64(-12)
	window := time.Second * -60
	_, err := NewLimiter(memoryStore, "test", limit, window)
	if err == nil {
		t.Errorf("limiter and window check is not working")
	}
}
