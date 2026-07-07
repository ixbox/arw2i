package credentials

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Credentials struct {
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	Expiration      time.Time
}

func FormatExport(c Credentials) string {
	parts := []string{
		"AWS_ACCESS_KEY_ID=" + c.AccessKeyID,
		"AWS_SECRET_ACCESS_KEY=" + c.SecretAccessKey,
		"AWS_SESSION_TOKEN=" + c.SessionToken,
	}
	return strings.Join(parts, " ")
}

func FormatDotenv(c Credentials) string {
	lines := []string{
		fmt.Sprintf("AWS_ACCESS_KEY_ID=%s", dotenvQuote(c.AccessKeyID)),
		fmt.Sprintf("AWS_SECRET_ACCESS_KEY=%s", dotenvQuote(c.SecretAccessKey)),
		fmt.Sprintf("AWS_SESSION_TOKEN=%s", dotenvQuote(c.SessionToken)),
	}
	if !c.Expiration.IsZero() {
		lines = append(lines, fmt.Sprintf("AWS_CREDENTIAL_EXPIRATION=%s", c.Expiration.UTC().Format(time.RFC3339)))
	}
	return strings.Join(lines, "\n")
}

func FormatJSON(c Credentials) (string, error) {
	payload := map[string]string{
		"AccessKeyId":     c.AccessKeyID,
		"SecretAccessKey": c.SecretAccessKey,
		"SessionToken":    c.SessionToken,
	}
	if !c.Expiration.IsZero() {
		payload["Expiration"] = c.Expiration.UTC().Format(time.RFC3339)
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func dotenvQuote(value string) string {
	if value == "" {
		return `""`
	}
	needsQuote := strings.ContainsAny(value, " #\t\n\"'$\\")
	if !needsQuote {
		return value
	}
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value)
	return `"` + escaped + `"`
}
