package credentials

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFormatExport(t *testing.T) {
	t.Parallel()

	got := FormatExport(Credentials{
		AccessKeyID:     "AKIAEXAMPLE",
		SecretAccessKey: "secret",
		SessionToken:    "token",
	})

	want := "AWS_ACCESS_KEY_ID=AKIAEXAMPLE AWS_SECRET_ACCESS_KEY=secret AWS_SESSION_TOKEN=token"
	if got != want {
		t.Fatalf("FormatExport() = %q, want %q", got, want)
	}
}

func TestFormatDotenv(t *testing.T) {
	t.Parallel()

	got := FormatDotenv(Credentials{
		AccessKeyID:     "AKIAEXAMPLE",
		SecretAccessKey: "secret",
		SessionToken:    "token",
	})

	want := []string{
		"AWS_ACCESS_KEY_ID=AKIAEXAMPLE",
		"AWS_SECRET_ACCESS_KEY=secret",
		"AWS_SESSION_TOKEN=token",
	}
	for _, line := range want {
		if !strings.Contains(got, line) {
			t.Fatalf("FormatDotenv() missing %q in:\n%s", line, got)
		}
	}
}

func TestFormatJSON(t *testing.T) {
	t.Parallel()

	got, err := FormatJSON(Credentials{
		AccessKeyID:     "AKIAEXAMPLE",
		SecretAccessKey: "secret",
		SessionToken:    "token",
	})
	if err != nil {
		t.Fatalf("FormatJSON() error = %v", err)
	}

	var parsed map[string]string
	if err := json.Unmarshal([]byte(got), &parsed); err != nil {
		t.Fatalf("FormatJSON() invalid json: %v", err)
	}

	if parsed["AccessKeyId"] != "AKIAEXAMPLE" {
		t.Fatalf("AccessKeyId = %q, want AKIAEXAMPLE", parsed["AccessKeyId"])
	}
	if parsed["SecretAccessKey"] != "secret" {
		t.Fatalf("SecretAccessKey = %q, want secret", parsed["SecretAccessKey"])
	}
	if parsed["SessionToken"] != "token" {
		t.Fatalf("SessionToken = %q, want token", parsed["SessionToken"])
	}
}
