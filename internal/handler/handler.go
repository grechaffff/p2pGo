package handler

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"p2p-registry/internal/model"
	"p2p-registry/internal/storage"
)

// Handler содержит хранилище и реализует HTTP-обработчики.
type Handler struct {
	store storage.Store
}

// New создаёт Handler.
func New(store storage.Store) *Handler {
	return &Handler{store: store}
}

// RegisterRoutes регистрирует маршруты.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/nodes", h.handleNodes)
	mux.HandleFunc("/nodes/", h.handleNodesByUser)
}

// handleNodes обрабатывает POST /nodes.
func (h *Handler) handleNodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.store.UpsertNode(r.Context(), req); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, model.RegisterResponse{
		UserID:   req.UserID,
		DeviceID: req.DeviceID,
		Status:   "ok",
	})
}

// handleNodesByUser обрабатывает GET /nodes/{user_id}.
func (h *Handler) handleNodesByUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Извлекаем user_id из URL: /nodes/{encoded_user_id}
	rawPath := r.URL.RawPath
	if rawPath == "" {
		rawPath = r.URL.Path
	}

	prefix := "/nodes/"
	if !strings.HasPrefix(rawPath, prefix) {
		writeError(w, http.StatusBadRequest, "invalid path")
		return
	}

	encodedUserID := strings.TrimPrefix(rawPath, prefix)
	if encodedUserID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	userID, err := url.PathUnescape(encodedUserID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id encoding")
		return
	}

	nodes, err := h.store.GetNodesByUser(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	if len(nodes) == 0 {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	writeJSON(w, http.StatusOK, model.UserNodesResponse{
		UserID: userID,
		Nodes:  nodes,
	})
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, model.ErrorResponse{Error: msg})
}
