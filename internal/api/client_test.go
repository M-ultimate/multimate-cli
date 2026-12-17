package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestErrorBodyIsDecoded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]string{"code": "MU-AUTH-004", "message": "Missing permission asset.write"})
	}))
	defer srv.Close()

	err := New(srv.URL, "t").Do(http.MethodGet, "/v1/assets", nil, nil, nil)
	var e *Error
	if !errors.As(err, &e) || e.Code != "MU-AUTH-004" || e.Status != 403 {
		t.Fatalf("got %v", err)
	}
}

func TestWritesCarryIdempotencyKeyAndBearer(t *testing.T) {
	var gotKey, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey, gotAuth = r.Header.Get("Idempotency-Key"), r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	if err := New(srv.URL, "abc").Do(http.MethodPost, "/x", nil, map[string]int{"a": 1}, nil); err != nil {
		t.Fatal(err)
	}
	if len(gotKey) != 32 || gotAuth != "Bearer abc" {
		t.Fatalf("key=%q auth=%q", gotKey, gotAuth)
	}
}
