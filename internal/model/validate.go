package model

import (
	"fmt"
	"strings"
)


func (r *RegisterRequest) Validate() error {
	// user_id
	if r.UserID == "" {
		return fmt.Errorf("user_id must not be empty")
	}
	if !strings.HasPrefix(r.UserID, "@") {
		return fmt.Errorf("user_id must start with @")
	}
	if !strings.Contains(r.UserID, ":") {
		return fmt.Errorf("user_id must contain :")
	}

	// device_id
	if r.DeviceID == "" {
		return fmt.Errorf("device_id must not be empty")
	}
	if len(r.DeviceID) > 64 {
		return fmt.Errorf("device_id must be at most 64 characters")
	}

	// public_key
	if r.PublicKey == "" {
		return fmt.Errorf("public_key must not be empty")
	}
	if len(r.PublicKey) < 8 {
		return fmt.Errorf("public_key must be at least 8 characters")
	}
	if len(r.PublicKey) > 256 {
		return fmt.Errorf("public_key must be at most 256 characters")
	}

	return nil
}
