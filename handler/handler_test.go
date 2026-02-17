package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type MockStore struct {
	saveFn func(url string) (string, error)
	getFn  func(code string) (string, error)
}

func (m *MockStore) SaveURL(ctx context.Context, url string) (string, error) {
	return m.saveFn(url)
}

func (m *MockStore) GetURL(ctx context.Context, code string) (string, error) {
	return m.getFn(code)
}

func TestHandleShorten(t *testing.T) {
	tests := []struct {
		name           string
		inputPayload   interface{}
		mockReturnCode string
		mockReturnErr  error
		expectedStatus int
	}{
		{
			name:           "Success",
			inputPayload:   ShortenRequest{URL: "https://google.com"},
			mockReturnCode: "abc123",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid JSON",
			inputPayload:   "not-json",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid URL Format",
			inputPayload:   ShortenRequest{URL: "not-a-url"},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Store Failure",
			inputPayload:   ShortenRequest{URL: "https://valid.com"},
			mockReturnErr:  errors.New("db down"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		mock := &MockStore{
			saveFn: func(url string) (string, error) {
				return tt.mockReturnCode, tt.mockReturnErr
			},
		}
		h := &Handler{Store: mock}

		var body []byte
		if s, ok := tt.inputPayload.(string); ok {
			body = []byte(s)
		} else {
			body, _ = json.Marshal(tt.inputPayload)
		}

		req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		h.HandleShorten(rr, req)

		if rr.Code != tt.expectedStatus {
			t.Errorf("expected status %v, got %v", tt.expectedStatus, rr.Code)
		}
	}
}

func TestHandleRedirect(t *testing.T) {

	tests := []struct {
		name           string
		code           string
		mockReturnUrl  string
		mockReturnErr  error
		expectedStatus int
	}{
		{
			name:           "Success Redirect",
			code:           "exists",
			mockReturnUrl:  "https://google.com",
			mockReturnErr:  nil,
			expectedStatus: http.StatusFound,
		},
		{
			name:           "Link Not Found",
			code:           "missing",
			mockReturnUrl:  "",
			mockReturnErr:  errors.New("not found"), // Simulating store.ErrNotFound
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Database Error",
			code:           "error123",
			mockReturnUrl:  "",
			mockReturnErr:  errors.New("connection failed"),
			expectedStatus: http.StatusNotFound, // Or StatusInternalServerError based on your handler logic
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &MockStore{
				getFn: func(code string) (string, error) {
					return tt.mockReturnUrl, tt.mockReturnErr
				},
			}

			h := &Handler{Store: mock}

			req := httptest.NewRequest(http.MethodGet, "/"+tt.code, nil)
			req.SetPathValue("code", tt.code)

			rr := httptest.NewRecorder()

			h.HandleRedirect(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("❌ %s: expected status %d, got %d", tt.name, tt.expectedStatus, rr.Code)
			} else {
				t.Logf("✅ %s: handled correctly", tt.name)
			}

			if tt.expectedStatus == http.StatusFound {
				loc := rr.Header().Get("Location")
				if loc != tt.mockReturnUrl {
					t.Errorf("expected location %s, got %s", tt.mockReturnUrl, loc)
				}
			}
		})
	}

}
