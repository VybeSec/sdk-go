package vybesec

import "regexp"

var scrubPatterns = []struct {
    pattern     *regexp.Regexp
    replacement string
}{
    {regexp.MustCompile(`sk-[a-zA-Z0-9]{20,}`), "[api-key]"},
    {regexp.MustCompile(`pk_live_[a-zA-Z0-9]{20,}`), "[stripe-key]"},
    {regexp.MustCompile(`whsec_[a-zA-Z0-9]{20,}`), "[webhook-secret]"},
    {regexp.MustCompile(`Bearer\\s+[a-zA-Z0-9\\-_.]{20,}`), "Bearer [token]"},
    {regexp.MustCompile(`eyJ[a-zA-Z0-9_-]{10,}\\.[a-zA-Z0-9_-]{10,}`), "[jwt]"},
    {regexp.MustCompile(`\\b[A-Za-z0-9._%+\\-]+@[A-Za-z0-9.\\-]+\\.[A-Za-z]{2,}\\b`), "[email]"},
    {regexp.MustCompile(`\\b\\d{4}[\\s\\-]?\\d{4}[\\s\\-]?\\d{4}[\\s\\-]?\\d{4}\\b`), "[card]"},
    {regexp.MustCompile(`\\b\\d{3}-\\d{2}-\\d{4}\\b`), "[ssn]"},
    {regexp.MustCompile(`(?i)"password"\\s*:\\s*"[^"]+"`), `"password":"[redacted]"`},
    {regexp.MustCompile(`(?i)"secret"\\s*:\\s*"[^"]+"`), `"secret":"[redacted]"`},
    {regexp.MustCompile(`(?i)"token"\\s*:\\s*"[^"]+"`), `"token":"[redacted]"`},
}

func scrubSensitiveData(input string) string {
    output := input
    for _, item := range scrubPatterns {
        output = item.pattern.ReplaceAllString(output, item.replacement)
    }
    return output
}
