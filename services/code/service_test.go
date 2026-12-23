package code

import (
	"errors"
	"testing"
	"time"
)

func TestCodeService_Exchange_WrongCode(t *testing.T) {
	memStore := NewMemoryStore()
	codeIns, errNewCode := NewCode("123", "cli-a", "/here", "openID", "name", time.Now().Add(time.Second*60))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	HashedCode := HashCode("1234")
	if err := memStore.Create(HashedCode, codeIns); err != nil {
		t.Fatal(err)
	}
	codeSvc := NewCodeService(memStore)

	_, errExchangeWrongCode := codeSvc.Exchange("12345", "cli-a", "/here")
	if errExchangeWrongCode == nil {
		t.Fatal("Exchange should have failed for wrong code")
	}
}
func TestCodeService_Exchange_WrongClientID(t *testing.T) {
	memStore := NewMemoryStore()
	codeIns, errNewCode := NewCode("123", "cli-a", "/here", "openID", "name", time.Now().Add(time.Second*60))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	HashedCode := HashCode("1234")
	if err := memStore.Create(HashedCode, codeIns); err != nil {
		t.Fatal(err)
	}
	codeSvc := NewCodeService(memStore)

	_, errExchangeWrongClientID := codeSvc.Exchange("1234", "cli-b", "/here")
	if errExchangeWrongClientID == nil {
		t.Fatal("Exchange should have failed fot wrong client id")
	}
}

func TestCodeService_Exchange_WrongRedirectURI(t *testing.T) {
	memStore := NewMemoryStore()
	codeIns, errNewCode := NewCode("123", "cli-a", "/here", "openID", "name", time.Now().Add(time.Second*60))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	HashedCode := HashCode("1234")
	if err := memStore.Create(HashedCode, codeIns); err != nil {
		t.Fatal(err)
	}
	codeSvc := NewCodeService(memStore)

	_, errExchangeWrongRedirectUri := codeSvc.Exchange("1234", "cli-a", "/here2")
	if errExchangeWrongRedirectUri == nil {
		t.Fatal("Exchange should have failed fot wrong redirect uri")
	}
}
func TestCodeService_Exchange_Twice(t *testing.T) {
	memStore := NewMemoryStore()
	codeIns, errNewCode := NewCode("123", "cli-a", "/here", "openID", "name", time.Now().Add(time.Second*60))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	HashedCode := HashCode("1234")
	if err := memStore.Create(HashedCode, codeIns); err != nil {
		t.Fatal(err)
	}
	codeSvc := NewCodeService(memStore)

	_, errExchange := codeSvc.Exchange("1234", "cli-a", "/here")
	if errExchange != nil {
		t.Fatal(errExchange)
	}
	_, errExchangeSecondRead := codeSvc.Exchange("1234", "cli-a", "/here")
	if errExchangeSecondRead == nil || !errors.Is(errExchangeSecondRead, ErrInvalidGrant) {
		t.Fatal("Exchange() should have returned an error in second read of same code")
	}
}
