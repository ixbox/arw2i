package main

import (
	"strings"
	"testing"
	"time"

	"github.com/ixbox/arw2i/internal/credentials"
)

func TestRenderOutputExport(t *testing.T) {
	t.Parallel()

	got, err := renderOutput("export", credentials.Credentials{
		AccessKeyID:     "AKIAEXAMPLE",
		SecretAccessKey: "secret",
		SessionToken:    "token",
	})
	if err != nil {
		t.Fatalf("renderOutput() error = %v", err)
	}
	if got != "AWS_ACCESS_KEY_ID=AKIAEXAMPLE AWS_SECRET_ACCESS_KEY=secret AWS_SESSION_TOKEN=token" {
		t.Fatalf("unexpected export output: %s", got)
	}
}

func TestRenderOutputUnsupportedFormat(t *testing.T) {
	t.Parallel()

	_, err := renderOutput("yaml", credentials.Credentials{})
	if err == nil || !strings.Contains(err.Error(), "unsupported format") {
		t.Fatalf("renderOutput() error = %v", err)
	}
}

func TestRunMissingRoleARN(t *testing.T) {
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("ROLE_ARN", "")
	t.Setenv("GITLAB_OIDC_TOKEN", "jwt-token")
	t.Setenv("CI_PROJECT_ID", "1")
	t.Setenv("CI_PIPELINE_ID", "2")

	if code := run([]string{}); code != 1 {
		t.Fatalf("run() = %d, want 1", code)
	}
}

func TestRunHelp(t *testing.T) {
	if code := run([]string{"-h"}); code != 0 {
		t.Fatalf("run(-h) = %d, want 0", code)
	}
}

func TestRenderOutputJSONIncludesExpiration(t *testing.T) {
	t.Parallel()

	got, err := renderOutput("json", credentials.Credentials{
		AccessKeyID:     "AKIAEXAMPLE",
		SecretAccessKey: "secret",
		SessionToken:    "token",
		Expiration:      time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("renderOutput() error = %v", err)
	}
	if !strings.Contains(got, `"Expiration":"2026-07-07T12:00:00Z"`) {
		t.Fatalf("unexpected json output: %s", got)
	}
}
