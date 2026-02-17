package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

type URLStore interface {
	SaveURL(ctx context.Context, url string) (string, error)
	GetURL(ctx context.Context, code string) (string, error)
}
type Handler struct {
	Store URLStore
}

func NewHandler(s URLStore, baseUrl string) *Handler {
	return &Handler{Store: s}
}

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortURL string `json:"short_url"`
}

func (h *Handler) HandleShorten(w http.ResponseWriter, r *http.Request) {
	var req ShortenRequest

	// limit json to 1mb
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	rawURL := NormalizeURL(req.URL)

	if !IsValidURL(rawURL) {
		http.Error(w, "Invalid URL format", http.StatusBadRequest)
		return
	}

	if IsSelfReferencing(rawURL, r.Host) {
		http.Error(w, "Cannot shorten links from this domain", http.StatusBadRequest)
		return
	}

	code, err := h.Store.SaveURL(r.Context(), rawURL)

	if err != nil {
		slog.Error("Save failed", "url", rawURL, "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}

	if err := json.NewEncoder(w).Encode(
		ShortenResponse{
			fmt.Sprintf("%s://%s/%s", scheme, r.Host, code),
		}); err != nil {
		slog.Error("encode failed", "error", err)
	}
}

func (h *Handler) HandleRedirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	originalUrl, err := h.Store.GetURL(r.Context(), code)
	if err != nil {
		http.Error(w, "Link not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, originalUrl, http.StatusFound)
}
