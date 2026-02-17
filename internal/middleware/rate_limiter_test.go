package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type mockStore struct {
	count int64
	err   error
}

func (m *mockStore) Incr(ctx context.Context, key string, window time.Duration) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	m.count++
	return m.count, nil
}

func TestValidateConfig_Panics(t *testing.T) {
	tests := []struct {
		name string
		cfg  RateLimitConfig
	}{
		{
			name: "nil store",
			cfg:  RateLimitConfig{Store: nil, Limit: 10, Window: time.Second},
		},
		{
			name: "invalid limit",
			cfg:  RateLimitConfig{Store: &mockStore{}, Limit: 0, Window: time.Second},
		},
		{
			name: "invalid window",
			cfg:  RateLimitConfig{Store: &mockStore{}, Limit: 10, Window: 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Errorf("expected panic but did not panic")
				}
			}()
			validateConfig(tt.cfg)
		})
	}
}

func TestRateLimiter_AllowsRequestUnderLimit(t *testing.T) {
	store := &mockStore{}

	cfg := RateLimitConfig{
		Store:  store,
		Limit:  5,
		Window: time.Second,
	}

	mw := NewRateLimiter(cfg)

	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler := mw(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:12345"

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if !nextCalled {
		t.Fatalf("expected next handler to be called")
	}

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestRateLimiter_ExceedsLimit(t *testing.T) {
	store := &mockStore{}

	cfg := RateLimitConfig{
		Store:  store,
		Limit:  1,
		Window: 2 * time.Second,
	}

	mw := NewRateLimiter(cfg)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := mw(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:12345"

	handler.ServeHTTP(httptest.NewRecorder(), req)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", rr.Code)
	}

	if rr.Header().Get("Retry-After") != "2" {
		t.Fatalf("expected Retry-After=2, got %s", rr.Header().Get("Retry-After"))
	}
}

func TestRateLimiter_StoreError_AllowsRequest(t *testing.T) {
	store := &mockStore{
		err: errors.New("redis down"),
	}

	cfg := RateLimitConfig{
		Store:  store,
		Limit:  5,
		Window: time.Second,
	}

	mw := NewRateLimiter(cfg)

	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler := mw(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:12345"

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if !nextCalled {
		t.Fatal("expected next handler to be called on store error")
	}

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200m got %d", rr.Code)
	}
}

func TestRateLimiter_InvalidRemoteAddr_AllowsRequest(t *testing.T) {
	store := &mockStore{}

	cfg := RateLimitConfig{
		Store:  store,
		Limit:  5,
		Window: time.Second,
	}

	mw := NewRateLimiter(cfg)

	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler := mw(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "invalid-ip"

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if !nextCalled {
		t.Fatal("expected next handler to be called")
	}

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

}
