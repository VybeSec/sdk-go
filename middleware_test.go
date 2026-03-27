package vybesec

import (
    "encoding/json"
    "errors"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"
)

func TestMiddlewareCaptures5xx(t *testing.T) {
    resetForTests()

    payloadCh := make(chan serverPayload, 1)
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer r.Body.Close()
        var payload []serverPayload
        if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
            t.Fatalf("decode payload failed: %v", err)
        }
        payloadCh <- payload[0]
        w.WriteHeader(http.StatusAccepted)
    }))
    defer server.Close()

    Init(Config{Key: "pk_test_key", IngestURL: server.URL})

    handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
        w.WriteHeader(http.StatusServiceUnavailable)
        _, _ = w.Write([]byte("unavailable"))
    }))

    req := httptest.NewRequest(http.MethodGet, "/health", nil)
    resp := httptest.NewRecorder()
    handler.ServeHTTP(resp, req)

    if resp.Code != http.StatusServiceUnavailable {
        t.Fatalf("expected 503 response, got %d", resp.Code)
    }

    select {
    case payload := <-payloadCh:
      if payload.ServerStatusCode == nil || *payload.ServerStatusCode != 503 {
            t.Fatalf("expected status 503 payload, got %v", payload.ServerStatusCode)
        }
    case <-time.After(2 * time.Second):
        t.Fatalf("expected middleware payload")
    }
}

func TestMiddlewareCapturesPanicsAndRepanics(t *testing.T) {
    resetForTests()

    payloadCh := make(chan serverPayload, 1)
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer r.Body.Close()
        var payload []serverPayload
        if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
            t.Fatalf("decode payload failed: %v", err)
        }
        payloadCh <- payload[0]
        w.WriteHeader(http.StatusAccepted)
    }))
    defer server.Close()

    Init(Config{Key: "pk_test_key", IngestURL: server.URL})

    handler := Middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
        panic(errors.New("boom"))
    }))

    defer func() {
        recovered := recover()
        if recovered == nil {
            t.Fatalf("expected panic to be re-thrown")
        }

        select {
        case payload := <-payloadCh:
            if payload.ServerStatusCode == nil || *payload.ServerStatusCode != 500 {
                t.Fatalf("expected status 500 payload, got %v", payload.ServerStatusCode)
            }
        case <-time.After(2 * time.Second):
            t.Fatalf("expected panic payload")
        }
    }()

    req := httptest.NewRequest(http.MethodPost, "/boom", nil)
    resp := httptest.NewRecorder()
    handler.ServeHTTP(resp, req)
}
