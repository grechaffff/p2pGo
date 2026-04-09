package model

import (
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     RegisterRequest
		wantErr string
	}{
		{
			name:    "valid request",
			req:     RegisterRequest{UserID: "@alice:example.com", DeviceID: "DEVICE1", PublicKey: "abc123xyz456"},
			wantErr: "",
		},
		{
			name:    "empty user_id",
			req:     RegisterRequest{UserID: "", DeviceID: "D1", PublicKey: "12345678"},
			wantErr: "user_id must not be empty",
		},
		{
			name:    "user_id without @",
			req:     RegisterRequest{UserID: "alice:example.com", DeviceID: "D1", PublicKey: "12345678"},
			wantErr: "user_id must start with @",
		},
		{
			name:    "user_id without colon",
			req:     RegisterRequest{UserID: "@aliceexample.com", DeviceID: "D1", PublicKey: "12345678"},
			wantErr: "user_id must contain :",
		},
		{
			name:    "empty device_id",
			req:     RegisterRequest{UserID: "@a:b", DeviceID: "", PublicKey: "12345678"},
			wantErr: "device_id must not be empty",
		},
		{
			name:    "device_id too long",
			req:     RegisterRequest{UserID: "@a:b", DeviceID: string(make([]byte, 65)), PublicKey: "12345678"},
			wantErr: "device_id must be at most 64 characters",
		},
		{
			name:    "empty public_key",
			req:     RegisterRequest{UserID: "@a:b", DeviceID: "D1", PublicKey: ""},
			wantErr: "public_key must not be empty",
		},
		{
			name:    "public_key too short",
			req:     RegisterRequest{UserID: "@a:b", DeviceID: "D1", PublicKey: "short"},
			wantErr: "public_key must be at least 8 characters",
		},
		{
			name:    "public_key too long",
			req:     RegisterRequest{UserID: "@a:b", DeviceID: "D1", PublicKey: string(make([]byte, 257))},
			wantErr: "public_key must be at most 256 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("expected no error, got: %v", err)
				}
				return
			}
			if err == nil {
				t.Errorf("expected error %q, got nil", tt.wantErr)
				return
			}
			if err.Error() != tt.wantErr {
				t.Errorf("expected error %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}
