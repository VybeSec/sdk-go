package vybesec

import (
    "fmt"
    "net/http"
)

type statusRecorder struct {
    http.ResponseWriter
    status int
}

func (w *statusRecorder) WriteHeader(status int) {
    w.status = status
    w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Write(body []byte) (int, error) {
    if w.status == 0 {
        w.status = http.StatusOK
    }
    return w.ResponseWriter.Write(body)
}

// Middleware captures panics and HTTP 5xx responses from net/http handlers.
// Panic behavior is preserved by re-throwing after capture.
func Middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

        defer func() {
            if recovered := recover(); recovered != nil {
                var err error
                switch value := recovered.(type) {
                case error:
                    err = value
                default:
                    err = fmt.Errorf("panic: %v", value)
                }

                CaptureError(err, Context{
                    Route:      r.URL.Path,
                    Method:     r.Method,
                    StatusCode: http.StatusInternalServerError,
                    Tags: map[string]string{
                        "capturedBy": "net-http-middleware",
                    },
                })

                panic(recovered)
            }

            if recorder.status >= 500 {
                CaptureError(
                    fmt.Errorf("%s %s returned %d", r.Method, r.URL.Path, recorder.status),
                    Context{
                        Route:      r.URL.Path,
                        Method:     r.Method,
                        StatusCode: recorder.status,
                        Tags: map[string]string{
                            "capturedBy": "net-http-middleware",
                        },
                    },
                )
            }
        }()

        next.ServeHTTP(recorder, r)
    })
}
