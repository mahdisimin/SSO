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

func TestClnSvc_AuthenticateClient(t *testing.T) {
	PublicApp, errNewA := NewClient("a", "public_app", "abc", []string{"//url_app_a"}, TypePublic)
	if errNewA != nil {
		t.Fatalf("NewClient() error = %v", errNewA)
	}
	ConfidentialApp, errNewB := NewClient("b", "Confidential_app", "def", []string{"//url_app_b"}, TypeConfidential)
	if errNewB != nil {
		t.Fatalf("NewClient() error = %v", errNewB)
	}
	ClientStore := NewMemoryStore()
	if err := ClientStore.Create(PublicApp); err != nil {
		t.Fatalf("ClientStore.Create() error = %v", err)
	}
	if er := ClientStore.Create(ConfidentialApp); er != nil {
		t.Fatalf("ClientStore.Create() error = %v", er)
	}
	clnSvc := NewClnService(ClientStore)

	tests := []struct {
		name        string
		service     *ClnSvc
		clientID    string
		secret      string
		appKind     TypeClient
		wantErr     bool
		sentinelErr error
	}{
		{"confidential with correct secret", clnSvc, "b", "def", TypeConfidential, false, nil},
		{"confidential with wrong secret", clnSvc, "b", "ghi", TypeConfidential, true, ErrInvalidClient},
		{"any app with unknown client_id", clnSvc, "c", "", TypeConfidential, true, ErrInvalidClient},
		{"public app", clnSvc, "a", "", TypePublic, true, ErrInvalidClient},
		{"any app with empty client_id", clnSvc, "", "def", TypePublic, true, ErrInvalidClient},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "confidential with correct secret" {
				client, _ := tt.service.AuthenticateClient(tt.clientID, tt.secret)
				if client.ID != tt.clientID {
					t.Errorf("clientID != clientID %v", client.ID)
				}
			}
			if _, err := tt.service.AuthenticateClient(tt.clientID, tt.secret); (err != nil) != tt.wantErr || !errors.Is(err, tt.sentinelErr) {
				t.Errorf("AuthenticateClient() error = %v, wantErr %v", err, tt.sentinelErr)
			}
		})
	}
}
