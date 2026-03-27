package vybesec

import (
    "encoding/json"
    "errors"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "time"
)

func TestInitSetsDefaults(t *testing.T) {
    resetForTests()

    Init(Config{Key: "pk_test_key"})
    cfg := getConfig()

    if cfg == nil {
        t.Fatalf("config not initialized")
    }
    if cfg.platform != "other" {
        t.Fatalf("expected default platform other, got %s", cfg.platform)
    }
    if cfg.runtime != "go" {
        t.Fatalf("expected runtime go, got %s", cfg.runtime)
    }
    if cfg.ingestURL != defaultIngestURL {
        t.Fatalf("expected default ingest URL, got %s", cfg.ingestURL)
    }
    if cfg.environment != "production" {
        t.Fatalf("expected production environment, got %s", cfg.environment)
    }
}

func TestCaptureErrorSendsExpectedPayload(t *testing.T) {
    resetForTests()

    payloadCh := make(chan serverPayload, 1)
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer r.Body.Close()

        var payload []serverPayload
        if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
            t.Fatalf("decode payload failed: %v", err)
        }
        if len(payload) != 1 {
            t.Fatalf("expected single payload, got %d", len(payload))
        }
        payloadCh <- payload[0]
        w.WriteHeader(http.StatusAccepted)
    }))
    defer server.Close()

    Init(Config{
        Key:         "pk_test_key",
        Platform:    "nextjs",
        Environment: "production",
        Release:     "api@1.2.3",
        IngestURL:   server.URL,
        Timeout:     500 * time.Millisecond,
    })

    CaptureError(errors.New("checkout failed"), Context{
        Route:       "/api/checkout",
        Method:      "POST",
        StatusCode:  500,
        RequestBody: `{"email":"person@example.com","token":"abc"}`,
        Tags: map[string]string{
            "component": "payments",
        },
    })

    select {
    case payload := <-payloadCh:
        if payload.Source != "server" {
            t.Fatalf("expected source server, got %s", payload.Source)
        }
        if payload.ServerRoute == nil || *payload.ServerRoute != "/api/checkout" {
            t.Fatalf("unexpected route: %v", payload.ServerRoute)
        }
        if payload.ServerMethod == nil || *payload.ServerMethod != "POST" {
            t.Fatalf("unexpected method: %v", payload.ServerMethod)
        }
        if payload.ServerStatusCode == nil || *payload.ServerStatusCode != 500 {
            t.Fatalf("unexpected status: %v", payload.ServerStatusCode)
        }
        if payload.RequestBody == nil || strings.Contains(*payload.RequestBody, "person@example.com") {
            t.Fatalf("expected request body to be scrubbed")
        }
        if payload.Platform != "nextjs" {
            t.Fatalf("expected platform nextjs, got %s", payload.Platform)
        }
        if payload.SdkVersion != sdkVersion {
            t.Fatalf("expected sdk version %s, got %s", sdkVersion, payload.SdkVersion)
        }
        if payload.SessionID == "" {
            t.Fatalf("expected session id")
        }
    case <-time.After(2 * time.Second):
        t.Fatalf("timed out waiting for ingest payload")
    }
}

func TestTransportFailureDoesNotPanic(t *testing.T) {
    resetForTests()

    Init(Config{
        Key:       "pk_test_key",
        IngestURL: "http://127.0.0.1:1",
        Timeout:   100 * time.Millisecond,
    })

    CaptureError(errors.New("send should fail"), Context{Route: "/test"})
    time.Sleep(150 * time.Millisecond)
}
