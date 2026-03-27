# vybesec-go

Go server SDK for VybeSec.

Module: `github.com/vybesec/vybesec-go`

## Install

```bash
go get github.com/vybesec/vybesec-go
```

## Usage

```go
package main

import (
  "errors"
  "net/http"

  vybesec "github.com/vybesec/vybesec-go"
)

func main() {
  vybesec.Init(vybesec.Config{
    Key:         "pk_live_YOUR_KEY",
    Platform:    "other",
    Environment: "production",
    Release:     "api@1.0.0",
  })

  mux := http.NewServeMux()
  mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    _, _ = w.Write([]byte("ok"))
  })

  mux.HandleFunc("/boom", func(w http.ResponseWriter, r *http.Request) {
    panic(errors.New("boom"))
  })

  _ = http.ListenAndServe(":8080", vybesec.Middleware(mux))
}
```

## Manual capture

```go
if err := runCheckout(); err != nil {
  vybesec.CaptureError(err, vybesec.Context{
    Route:      "/api/checkout",
    Method:     "POST",
    StatusCode: 500,
    RequestBody: `{"token":"abc","email":"person@example.com"}`,
    Tags: map[string]string{
      "component": "payments",
    },
  })
}
```

## Notes

- Uses `POST /v1/server-events/{publicKey}` with existing server payload schema.
- Non-blocking best-effort transport; send failures never crash the host app.
- Middleware captures panics and 5xx responses and preserves default control flow.
