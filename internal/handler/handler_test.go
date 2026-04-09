package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"p2p-registry/internal/model"
)



type mockStore struct {
	nodes map[string][]model.Node 
}

func newMockStore() *mockStore {
	return &mockStore{nodes: make(map[string][]model.Node)}
}

func (m *mockStore) UpsertNode(_ context.Context, req model.RegisterRequest) error {
	list := m.nodes[req.UserID]
	for i, n := range list {
		if n.DeviceID == req.DeviceID {
			list[i].PublicKey = req.PublicKey
			list[i].UpdatedAt = time.Now().UTC()
			m.nodes[req.UserID] = list
			return nil
		}
	}
	m.nodes[req.UserID] = append(list, model.Node{
		DeviceID:  req.DeviceID,
		PublicKey: req.PublicKey,
		UpdatedAt: time.Now().UTC(),
	})
	return nil
}

func (m *mockStore) GetNodesByUser(_ context.Context, userID string) ([]model.Node, error) {
	return m.nodes[userID], nil
}

func (m *mockStore) Close() {}

// --- tests ---

func TestPostNodes_Success(t *testing.T) {
	store := newMockStore()
	h := New(store)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	body := `{"user_id":"@alice:example.com","device_id":"D1","public_key":"abcdef1234"}`
	req := httptest.NewRequest(http.MethodPost, "/nodes", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp model.RegisterResponse
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp.Status != "ok" {
		t.Errorf("expected status ok, got %s", resp.Status)
	}
	if resp.UserID != "@alice:example.com" {
		t.Errorf("unexpected user_id: %s", resp.UserID)
	}
}

func TestPostNodes_ValidationError(t *testing.T) {
	store := newMockStore()
	h := New(store)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	body := `{"user_id":"bad","device_id":"D1","public_key":"abcdef1234"}`
	req := httptest.NewRequest(http.MethodPost, "/nodes", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}

	var errResp model.ErrorResponse
	json.NewDecoder(rec.Body).Decode(&errResp)
	if errResp.Error == "" {
		t.Error("expected error message")
	}
}

func TestPostNodes_InvalidJSON(t *testing.T) {
	store := newMockStore()
	h := New(store)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/nodes", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestGetNodes_Success(t *testing.T) {
	store := newMockStore()
	store.nodes["@alice:example.com"] = []model.Node{
		{DeviceID: "D1", PublicKey: "key12345678", UpdatedAt: time.Now().UTC()},
	}
	h := New(store)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/nodes/%40alice%3Aexample.com", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp model.UserNodesResponse
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp.UserID != "@alice:example.com" {
		t.Errorf("unexpected user_id: %s", resp.UserID)
	}
	if len(resp.Nodes) != 1 {
		t.Errorf("expected 1 node, got %d", len(resp.Nodes))
	}
}

func TestGetNodes_NotFound(t *testing.T) {
	store := newMockStore()
	h := New(store)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/nodes/%40nobody%3Aexample.com", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestPostNodes_MethodNotAllowed(t *testing.T) {
	store := newMockStore()
	h := New(store)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/nodes", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

func TestPostNodes_Upsert(t *testing.T) {
	store := newMockStore()
	h := New(store)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// Register first time
	body1 := `{"user_id":"@bob:example.com","device_id":"D1","public_key":"key_v1_12345"}`
	req1 := httptest.NewRequest(http.MethodPost, "/nodes", bytes.NewBufferString(body1))
	req1.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	mux.ServeHTTP(rec1, req1)

	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec1.Code)
	}

	// Update same device
	body2 := `{"user_id":"@bob:example.com","device_id":"D1","public_key":"key_v2_12345"}`
	req2 := httptest.NewRequest(http.MethodPost, "/nodes", bytes.NewBufferString(body2))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec2.Code)
	}

	// Verify only one node exists with updated key
	nodes := store.nodes["@bob:example.com"]
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node after upsert, got %d", len(nodes))
	}
	if nodes[0].PublicKey != "key_v2_12345" {
		t.Errorf("expected updated key, got %s", nodes[0].PublicKey)
	}
}
