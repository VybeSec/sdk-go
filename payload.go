package vybesec

type serverPayload struct {
    Type             string            `json:"type"`
    Message          string            `json:"message"`
    StackTrace       string            `json:"stackTrace"`
    ErrorType        string            `json:"errorType"`
    Source           string            `json:"source"`
    ServerRuntime    string            `json:"serverRuntime,omitempty"`
    ServerPlatform   string            `json:"serverPlatform,omitempty"`
    ServerRoute      *string           `json:"serverRoute,omitempty"`
    ServerMethod     *string           `json:"serverMethod,omitempty"`
    ServerStatusCode *int              `json:"serverStatusCode,omitempty"`
    RequestBody      *string           `json:"requestBody,omitempty"`
    Platform         string            `json:"platform,omitempty"`
    Environment      string            `json:"environment,omitempty"`
    Release          string            `json:"release,omitempty"`
    SdkVersion       string            `json:"sdkVersion,omitempty"`
    Timestamp        int64             `json:"timestamp"`
    Tags             map[string]string `json:"tags,omitempty"`
    SessionID        string            `json:"sessionId,omitempty"`
}
