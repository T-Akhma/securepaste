package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/just/securepaste/internal/crypto"
	"github.com/just/securepaste/internal/models"
	"github.com/just/securepaste/internal/storage"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to SecurePaste")
}

type Handler struct {
	Store storage.PasteStore
}

func NewHandler(store storage.PasteStore) *Handler {
	return &Handler{Store: store}
}

type createPasteRequest struct {
	Content string `json:"content"`
	TTL     int    `json:"ttl"`
	OneTime bool   `json:"one_time"`
}

type createPasteResponse struct {
	ID        string    `json:"id"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (h *Handler) CreatePaste(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req createPasteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Content == "" || req.TTL <= 0 {
		http.Error(w, "invalid input", http.StatusBadRequest)
		return
	}
	key := []byte("12345678901234567890123456789012") // временный ключ на 32 байта

	encrypted, err := crypto.EncryptAES(key, req.Content)
	if err != nil {
		http.Error(w, "encryption failed", http.StatusInternalServerError)
		return
	}

	paste := &models.Paste{
		ID:        uuid.New().String(),
		Content:   encrypted,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(time.Duration(req.TTL) * time.Second),
		OneTime:   req.OneTime,
	}

	if err := h.Store.Save(paste); err != nil {
		http.Error(w, "cannot save paste: "+err.Error(), http.StatusInternalServerError)
		return
	}

	res := createPasteResponse{
		ID:        paste.ID,
		ExpiresAt: paste.ExpiresAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)

	fmt.Println("[POST /paste] created id:", paste.ID)
}

func (h *Handler) GetPaste(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 4 || parts[3] == "" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	id := parts[3]

	paste, err := h.Store.Get(id)
	if err != nil {
		http.Error(w, "database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if paste == nil {
		http.Error(w, "not found or expired", http.StatusFound)
		return
	}

	key := []byte("12345678901234567890123456789012")
	decrypted, err := crypto.DecryptAES(key, paste.Content)
	if err != nil {
		http.Error(w, "decryption failed", http.StatusInternalServerError)
		return
	}
	paste.Content = decrypted

	if paste.OneTime {
		if err := h.Store.Delete(id); err != nil {
			fmt.Println("delete error", err)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(paste)

	fmt.Println("[GET /paste]", id, "→ success")
}

func (h *Handler) DeletePaste(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	fmt.Println("DEBUG path:", r.URL.Path)

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	fmt.Println("DEBUG parts:", parts)

	if len(parts) != 3 || parts[2] == "" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	id := parts[2]

	if err := h.Store.Delete(id); err != nil {
		http.Error(w, "delete failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	fmt.Println("[DELETE /paste]", id, "→ deleted")
}
