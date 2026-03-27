package vybesec

import (
    "strings"
    "testing"
)

func TestScrubberRedactsSensitiveValues(t *testing.T) {
    input := `Bearer abcdefghijklmnopqrstuvwxyz12345 email=test@example.com {"password":"hunter2","token":"abcd","secret":"xyz"} card=4242 4242 4242 4242 ssn=123-45-6789 jwt=eyJabc1234567890.zzzzzzzzzzzzzzzz`

    scrubbed := scrubSensitiveData(input)

    expectedTokens := []string{
        "Bearer [token]",
        "[email]",
        `"password":"[redacted]"`,
        `"secret":"[redacted]"`,
        `"token":"[redacted]"`,
        "[card]",
        "[ssn]",
        "[jwt]",
    }

    for _, token := range expectedTokens {
        if !strings.Contains(scrubbed, token) {
            t.Fatalf("expected scrubbed output to contain %q", token)
        }
    }
}

func TestRequestBodyIsTruncatedTo500Chars(t *testing.T) {
    long := strings.Repeat("x", 700)
    body := truncateRequestBody(long)

    if body == nil {
        t.Fatalf("expected body")
    }
    if len(*body) != 500 {
        t.Fatalf("expected 500 chars, got %d", len(*body))
    }
}
