package vybesec

import (
    "bytes"
    "crypto/rand"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "os"
    "strings"
    "sync"
    "time"
)

const (
    sdkVersion      = "0.1.0"
    defaultIngestURL = "https://vybesec-ingest.hexeldigitalstudio.workers.dev"
)

// Config configures the VybeSec Go SDK.
type Config struct {
    Key            string
    Platform       string
    Runtime        string
    ServerPlatform string
    Environment    string
    Release        string
    IngestURL      string
    Timeout        time.Duration
    Debug          bool
    IgnoreErrors   []string
}

// Context contains request-level metadata for captured server errors.
type Context struct {
    Route       string
    Method      string
    StatusCode  int
    RequestBody string
    Tags        map[string]string
    SessionID   string
}

type internalConfig struct {
    key            string
    platform       string
    runtime        string
    serverPlatform string
    environment    string
    release        string
    ingestURL      string
    timeout        time.Duration
    debug          bool
    ignoreErrors   []string
}

var (
    configMu      sync.RWMutex
    currentConfig *internalConfig
    httpClient    = &http.Client{Timeout: 2 * time.Second}
)

// Init initializes global SDK configuration.
func Init(cfg Config) {
    runtime := cfg.Runtime
    if runtime == "" {
        runtime = "go"
    }

    serverPlatform := cfg.ServerPlatform
    if serverPlatform == "" {
        serverPlatform = detectServerPlatform()
    }

    environment := cfg.Environment
    if environment == "" {
        environment = detectEnvironment()
    }

    ingestURL := strings.TrimRight(cfg.IngestURL, "/")
    if ingestURL == "" {
        ingestURL = defaultIngestURL
    }

    timeout := cfg.Timeout
    if timeout <= 0 {
        timeout = 2 * time.Second
    }

    config := &internalConfig{
        key:            cfg.Key,
        platform:       defaultString(cfg.Platform, "other"),
        runtime:        runtime,
        serverPlatform: serverPlatform,
        environment:    environment,
        release:        cfg.Release,
        ingestURL:      ingestURL,
        timeout:        timeout,
        debug:          cfg.Debug,
        ignoreErrors:   cfg.IgnoreErrors,
    }

    configMu.Lock()
    currentConfig = config
    httpClient = &http.Client{Timeout: timeout}
    configMu.Unlock()
}

// CaptureError manually captures and sends a server-side error.
func CaptureError(err error, ctx Context) {
    if err == nil {
        return
    }

    cfg := getConfig()
    if cfg == nil {
        return
    }
    if cfg.key == "" {
        logDebug(cfg, "[VybeSec] capture skipped: key is empty")
        return
    }

    message := scrubSensitiveData(err.Error())
    for _, ignore := range cfg.ignoreErrors {
        if ignore != "" && strings.Contains(message, ignore) {
            return
        }
    }

    payload := serverPayload{
        Type:            "error",
        Message:         message,
        StackTrace:      scrubSensitiveData(fmt.Sprintf("%+v", err)),
        ErrorType:       inferErrorType(err),
        Source:          "server",
        ServerRuntime:   cfg.runtime,
        ServerPlatform:  cfg.serverPlatform,
        ServerRoute:     emptyToNil(ctx.Route),
        ServerMethod:    emptyToNil(ctx.Method),
        ServerStatusCode: intToNil(ctx.StatusCode),
        RequestBody:     truncateRequestBody(scrubSensitiveData(ctx.RequestBody)),
        Platform:        cfg.platform,
        Environment:     cfg.environment,
        Release:         cfg.release,
        SdkVersion:      sdkVersion,
        Timestamp:       time.Now().UnixMilli(),
        Tags:            copyTags(ctx.Tags),
        SessionID:       defaultString(ctx.SessionID, generateSessionID()),
    }

    sendToIngest(cfg, payload)
}

func sendToIngest(cfg *internalConfig, payload serverPayload) {
    go func() {
        body, err := json.Marshal([]serverPayload{payload})
        if err != nil {
            logDebug(cfg, fmt.Sprintf("[VybeSec] marshal failed: %v", err))
            return
        }

        url := fmt.Sprintf("%s/v1/server-events/%s", cfg.ingestURL, cfg.key)
        req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
        if err != nil {
            logDebug(cfg, fmt.Sprintf("[VybeSec] request build failed: %v", err))
            return
        }
        req.Header.Set("Content-Type", "application/json")

        resp, err := httpClient.Do(req)
        if err != nil {
            logDebug(cfg, fmt.Sprintf("[VybeSec] send failed: %v", err))
            return
        }
        _, _ = io.Copy(io.Discard, resp.Body)
        _ = resp.Body.Close()
    }()
}

func getConfig() *internalConfig {
    configMu.RLock()
    defer configMu.RUnlock()
    return currentConfig
}

func inferErrorType(err error) string {
    type typedError interface{
        Type() string
    }
    if te, ok := err.(typedError); ok && te.Type() != "" {
        return te.Type()
    }

    name := fmt.Sprintf("%T", err)
    if strings.HasPrefix(name, "*") {
        return name[1:]
    }
    return name
}

func copyTags(tags map[string]string) map[string]string {
    if len(tags) == 0 {
        return map[string]string{}
    }
    out := make(map[string]string, len(tags))
    for k, v := range tags {
        out[k] = v
    }
    return out
}

func intToNil(value int) *int {
    if value == 0 {
        return nil
    }
    v := value
    return &v
}

func truncateRequestBody(value string) *string {
    if value == "" {
        return nil
    }
    if len(value) > 500 {
        truncated := value[:500]
        return &truncated
    }
    return &value
}

func emptyToNil(value string) *string {
    trimmed := strings.TrimSpace(value)
    if trimmed == "" {
        return nil
    }
    return &trimmed
}

func defaultString(value, fallback string) string {
    if strings.TrimSpace(value) == "" {
        return fallback
    }
    return value
}

func generateSessionID() string {
    buf := make([]byte, 8)
    if _, err := rand.Read(buf); err != nil {
        return fmt.Sprintf("%d", time.Now().UnixNano())
    }
    return hex.EncodeToString(buf)
}

func detectEnvironment() string {
    if env := strings.TrimSpace(os.Getenv("VYBESEC_ENV")); env != "" {
        return env
    }
    if env := strings.TrimSpace(os.Getenv("GO_ENV")); env != "" {
        return env
    }
    if env := strings.TrimSpace(os.Getenv("ENV")); env != "" {
        return env
    }
    return "production"
}

func detectServerPlatform() string {
    switch {
    case os.Getenv("VERCEL") != "":
        return "vercel"
    case os.Getenv("RAILWAY_ENVIRONMENT") != "":
        return "railway"
    case os.Getenv("RENDER") != "":
        return "render"
    case os.Getenv("FLY_APP_NAME") != "":
        return "fly"
    case os.Getenv("REPL_ID") != "":
        return "replit"
    default:
        return "unknown"
    }
}

func logDebug(cfg *internalConfig, message string) {
    if cfg != nil && cfg.debug {
        _, _ = fmt.Fprintln(os.Stderr, message)
    }
}

// test helper
func resetForTests() {
    configMu.Lock()
    defer configMu.Unlock()
    currentConfig = nil
    httpClient = &http.Client{Timeout: 2 * time.Second}
}
