package code

import (
	"strings"
	"testing"
)

func TestNewCode(t *testing.T) {
	codeStr1, err1 := NewKeyCode()
	if err1 != nil {
		t.Fatal(err1)
	}
	if len(codeStr1) != 43 {
		t.Errorf("NewCode expect length 43, got %d", len(codeStr1))
	}
	if strings.Contains(codeStr1, "+") || strings.Contains(codeStr1, "/") || strings.Contains(codeStr1, "/") {
		t.Errorf("NewCode contains + or / or =, got %s", codeStr1)
	}
	codeStr2, err2 := NewKeyCode()
	if err2 != nil {
		t.Fatal(err2)
	}
	if codeStr2 == codeStr1 {
		t.Errorf("NewCode expect new code to be different, got %s", codeStr2)
	}
}

func TestHashCode(t *testing.T) {
	hashStrA, errA := HashCode("testa")
	if errA != nil {
		t.Fatal(errA)
	}
	hashStrA1, errA1 := HashCode("testa")
	if errA1 != nil {
		t.Fatal(errA1)
	}
	if hashStrA != hashStrA1 {
		t.Errorf("HashCode expect %s, got %s", hashStrA, hashStrA1)
	}
	hashStrB, errB := HashCode("testb")
	if errB != nil {
		t.Fatal(errB)
	}
	if hashStrB == hashStrA {
		t.Errorf("HashCode expect new code to be different, got %s", hashStrA)
	}
	if hashStrA == "testa" || hashStrB == "testb" || hashStrA1 == "testa" {
		t.Errorf("HashCode should have been generated a new code, got %s", hashStrA)
	}

}
