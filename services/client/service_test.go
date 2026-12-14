package client

import (
	"errors"
	"testing"
)

func TestClnSvc_ValidateReq(t *testing.T) {

	tests := []struct {
		name         string
		request      ClnSvc
		scope        string
		responseType string
		sentinel     error
	}{
		{name: "Test", request: ClnSvc{}, scope: "openID", responseType: "", sentinel: ErrInvalidRequest},
		{name: "Test", request: ClnSvc{}, scope: "openID", responseType: "token", sentinel: ErrUnsupportedResponseType},
		{name: "Test", request: ClnSvc{}, scope: "profile", responseType: "code", sentinel: ErrInvalidScope},
		{name: "Test", request: ClnSvc{}, scope: "openid admin", responseType: "code", sentinel: ErrInvalidScope},
		{name: "Test", request: ClnSvc{}, scope: "openid admin", responseType: "code", sentinel: ErrInvalidScope},
		{name: "Test", request: ClnSvc{}, scope: "openid profile email", responseType: "code", sentinel: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.request.ValidateReq(tt.responseType, tt.scope); !errors.Is(err, tt.sentinel) {
				t.Errorf("ValidateReq() error = %v, wantErr %v", err, tt.sentinel)
			}
		})
	}
}

func Test