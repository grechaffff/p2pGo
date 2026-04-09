package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"p2p-registry/internal/handler"
	"p2p-registry/internal/model"
	"p2p-registry/internal/storage"
)

func setupTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:test@localhost:5432/p2p_registry?sslmode=disable"
	}

	ctx := context.Background()
	store, err := storage.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("failed to connect to DB: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	mux := http.NewServeMux()
	h := handler.New(store)
	h.RegisterRoutes(mux)

	return httptest.NewServer(mux)
}

func TestIntegration_FullFlow(t *testing.T) {
	srv := setupTestServer(t)
	defer srv.Close()

	// --- 1. Register first node ---
	t.Run("register_node_1", func(t *testing.T) {
		body := `{"user_id":"@test:integration.com","device_id":"DEV1","public_key":"integration_key_001"}`
		resp, err := http.Post(srv.URL+"/nodes", "application/json", bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			b, _ := io.ReadAll(resp.Body)
			t.Fatalf("expected 200, got %d: %s", resp.StatusCode, string(b))
		}

		var r model.RegisterResponse
		json.NewDecoder(resp.Body).Decode(&r)
		assertEqual(t, "ok", r.Status)
		assertEqual(t, "@test:integration.com", r.UserID)
		assertEqual(t, "DEV1", r.DeviceID)
		fmt.Println("  ✓ Node registered successfully")
	})

	// --- 2. Register second device ---
	t.Run("register_node_2", func(t *testing.T) {
		body := `{"user_id":"@test:integration.com","device_id":"DEV2","public_key":"integration_key_002"}`
		resp, err := http.Post(srv.URL+"/nodes", "application/json", bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		fmt.Println("  ✓ Second device registered")
	})

	// --- 3. Update existing node (upsert) ---
	t.Run("upsert_node", func(t *testing.T) {
		body := `{"user_id":"@test:integration.com","device_id":"DEV1","public_key":"updated_key_999"}`
		resp, err := http.Post(srv.URL+"/nodes", "application/json", bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		fmt.Println("  ✓ Node updated (upsert)")
	})

	// --- 4. Get all nodes for user ---
	t.Run("get_nodes", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/nodes/%40test%3Aintegration.com")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			b, _ := io.ReadAll(resp.Body)
			t.Fatalf("expected 200, got %d: %s", resp.StatusCode, string(b))
		}

		var r model.UserNodesResponse
		json.NewDecoder(resp.Body).Decode(&r)

		assertEqual(t, "@test:integration.com", r.UserID)
		if len(r.Nodes) != 2 {
			t.Fatalf("expected 2 nodes, got %d", len(r.Nodes))
		}

		// Check that DEV1 has updated key
		for _, n := range r.Nodes {
			if n.DeviceID == "DEV1" {
				assertEqual(t, "updated_key_999", n.PublicKey)
			}
		}
		fmt.Println("  ✓ Got 2 nodes, DEV1 key is updated")
	})

	// --- 5. Get nodes for unknown user → 404 ---
	t.Run("user_not_found", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/nodes/%40unknown%3Aexample.com")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 404 {
			t.Fatalf("expected 404, got %d", resp.StatusCode)
		}

		var e model.ErrorResponse
		json.NewDecoder(resp.Body).Decode(&e)
		assertEqual(t, "user not found", e.Error)
		fmt.Println("  ✓ 404 for unknown user")
	})

	// --- 6. Validation errors ---
	t.Run("validation_user_id_no_at", func(t *testing.T) {
		body := `{"user_id":"bad","device_id":"D1","public_key":"12345678"}`
		resp, err := http.Post(srv.URL+"/nodes", "application/json", bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 400 {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
		fmt.Println("  ✓ 400 for invalid user_id (no @)")
	})

	t.Run("validation_empty_key", func(t *testing.T) {
		body := `{"user_id":"@a:b","device_id":"D1","public_key":""}`
		resp, err := http.Post(srv.URL+"/nodes", "application/json", bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 400 {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
		fmt.Println("  ✓ 400 for empty public_key")
	})

	t.Run("validation_short_key", func(t *testing.T) {
		body := `{"user_id":"@a:b","device_id":"D1","public_key":"short"}`
		resp, err := http.Post(srv.URL+"/nodes", "application/json", bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 400 {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
		fmt.Println("  ✓ 400 for short public_key")
	})

	t.Run("invalid_json", func(t *testing.T) {
		resp, err := http.Post(srv.URL+"/nodes", "application/json", bytes.NewBufferString("{broken"))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 400 {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
		fmt.Println("  ✓ 400 for invalid JSON")
	})

	t.Run("method_not_allowed", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/nodes")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 405 {
			t.Fatalf("expected 405, got %d", resp.StatusCode)
		}
		fmt.Println("  ✓ 405 for GET /nodes")
	})
}

func assertEqual(t *testing.T, expected, actual string) {
	t.Helper()
	if expected != actual {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}
