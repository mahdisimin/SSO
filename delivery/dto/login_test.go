package dto

import (
	"strings"
	"testing"
)

func TestLoginRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		request LoginRequest
		wantErr bool
	}{
		{"valid", LoginRequest{"mahdi", "1234", "/auhtorize"}, false},
		{"empty username", LoginRequest{"", "1234", "/auhtorize"}, true},
		{"spaces only", LoginRequest{"   ", "1234", "/auhtorize"}, true},
		{"empty password", LoginRequest{"mahdi", "", "/auhtorize"}, true},
		{"password too long", LoginRequest{"mahdi", strings.Repeat("a", 73), "/auhtorize"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.request.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("LoginRequest.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateReturnURL(t *testing.T) {
	tests := []struct {
		name        string
		request     LoginRequest
		returnValue bool
	}{
		{"valid", LoginRequest{"", "", "/authorize?client_id=x"}, true},
		{"valid", LoginRequest{"", "", ""}, false},
		{"valid", LoginRequest{"", "", "/me"}, false},
		{"valid", LoginRequest{"", "", "//evil.com/authorize"}, false},
		{"valid", LoginRequest{"", "", "https://evil.com/authorize"}, false},
		{"valid", LoginRequest{"", "", "/\\evil.com"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if ok := tt.request.ValidateReturnURL(); ok != tt.returnValue {
				t.Errorf("LoginRequest.ValidateReturnURL() = %v, want %v", ok, tt.returnValue)
			}
		})
	}
}
