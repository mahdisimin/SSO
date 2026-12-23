package code

import (
	"errors"
	"testing"
	"time"
)

func TestMemoryStore_CreateAndConsume(t *testing.T) {
	memStore := NewMemoryStore()
	codeIns, errNewCode := NewCode("Mahdi", "1234", "/here", "openID", "name", time.Now().Add(time.Second*60))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	if err := memStore.Create("123456789", codeIns); err != nil {
		t.Fatal(err)
	}
	getCodeIns, errGet := memStore.Consume("123456789")
	if errGet != nil {
		t.Fatal(errGet)
	}
	if getCodeIns != codeIns {
		t.Fatal(getCodeIns)
	}
}

func TestMemoryStore_ConsumeTwice(t *testing.T) {
	memStore := NewMemoryStore()
	codeIns, errNewCode := NewCode("Mahdi", "1234", "/here", "openID", "name", time.Now().Add(time.Second*60))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	if err := memStore.Create("123456789", codeIns); err != nil {
		t.Fatal(err)
	}
	getCodeIns, errGet := memStore.Consume("123456789")
	if errGet != nil {
		t.Fatal(errGet)
	}
	_, errGet2 := memStore.Consume("123456789")
	if !errors.Is(errGet2, ErrNotFound) {
		t.Fatalf("need Not found ErrNotFound but get: %s", getCodeIns)
	}
}

func TestMemoryStore_ConsumeNotExistedCode(t *testing.T) {
	memStore := NewMemoryStore()
	codeIns, errNewCode := NewCode("Mahdi", "1234", "/here", "openID", "name", time.Now().Add(time.Second*60))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	if err := memStore.Create("123456789", codeIns); err != nil {
		t.Fatal(err)
	}
	codeIns2, errGet := memStore.Consume("123456")
	if !errors.Is(errGet, ErrNotFound) {
		t.Fatalf("need not found ErrNotFound but get: %s", codeIns2)
	}
}

func TestMemoryStore_ConsumeExpiredCode(t *testing.T) {
	memStore := NewMemoryStore()
	codeIns, errNewCode := NewCode("Mahdi", "1234", "/here", "openID", "name", time.Now().Add(time.Second*(-60)))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	if err := memStore.Create("123456789", codeIns); err != nil {
		t.Fatal(err)
	}
	codeIns2, errGet := memStore.Consume("123456789")
	if !errors.Is(errGet, ErrNotFound) {
		t.Fatalf("need not found ErrNotFound but get: %s", codeIns2)
	}
}
