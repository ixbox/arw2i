package config

import (
	"strings"
	"testing"
)

func TestResolveGitLabRunnerSessionName(t *testing.T) {
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("ROLE_ARN", "arn:aws:iam::123456789012:role/example")
	t.Setenv("GITLAB_OIDC_TOKEN", "jwt-token")
	t.Setenv("CI_PROJECT_ID", "99")
	t.Setenv("CI_PIPELINE_ID", "42")

	cfg, err := Resolve(Flags{})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if cfg.WebIdentityToken != "jwt-token" {
		t.Fatalf("WebIdentityToken = %q", cfg.WebIdentityToken)
	}
	if cfg.RoleSessionName != "GitLabRunner-99-42" {
		t.Fatalf("RoleSessionName = %q, want GitLabRunner-99-42", cfg.RoleSessionName)
	}
	if cfg.DurationSeconds != 3600 {
		t.Fatalf("DurationSeconds = %d, want 3600", cfg.DurationSeconds)
	}
}

func TestResolveUsesROLE_SESSION_NAMEEnv(t *testing.T) {
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("ROLE_ARN", "arn:aws:iam::123456789012:role/example")
	t.Setenv("GITLAB_OIDC_TOKEN", "jwt-token")
	t.Setenv("ROLE_SESSION_NAME", "ci-42")
	t.Setenv("CI_PROJECT_ID", "99")
	t.Setenv("CI_PIPELINE_ID", "42")

	cfg, err := Resolve(Flags{})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if cfg.RoleSessionName != "ci-42" {
		t.Fatalf("RoleSessionName = %q, want ci-42", cfg.RoleSessionName)
	}
}

func TestResolveRequiresGitLabCIWithoutExplicitFlags(t *testing.T) {
	t.Setenv("GITLAB_CI", "")
	_, err := Resolve(Flags{})
	if err == nil || !strings.Contains(err.Error(), "GitLab CI") {
		t.Fatalf("Resolve() error = %v, want GitLab CI required", err)
	}
}

func TestResolveRequiresSessionNameWhenCIVarsMissing(t *testing.T) {
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("ROLE_ARN", "arn:aws:iam::123456789012:role/example")
	t.Setenv("GITLAB_OIDC_TOKEN", "jwt-token")
	t.Setenv("CI_PROJECT_ID", "")
	t.Setenv("CI_PIPELINE_ID", "")

	_, err := Resolve(Flags{})
	if err == nil || !strings.Contains(err.Error(), "role-session-name") {
		t.Fatalf("Resolve() error = %v, want role-session-name required", err)
	}
}

func TestResolveRequiresRoleARN(t *testing.T) {
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("ROLE_ARN", "")
	_, err := Resolve(Flags{})
	if err == nil || !strings.Contains(err.Error(), "role-arn") {
		t.Fatalf("Resolve() error = %v, want role-arn required", err)
	}
}

func TestResolveRequiresWebIdentityToken(t *testing.T) {
	t.Setenv("GITLAB_CI", "true")
	t.Setenv("ROLE_ARN", "arn:aws:iam::123456789012:role/example")
	t.Setenv("GITLAB_OIDC_TOKEN", "")
	t.Setenv("AWS_ID_TOKEN", "")
	_, err := Resolve(Flags{RoleARN: "arn:aws:iam::123456789012:role/example"})
	if err == nil || !strings.Contains(err.Error(), "web-identity-token") {
		t.Fatalf("Resolve() error = %v, want web-identity-token required", err)
	}
}

func TestResolveFlagsOverrideEnv(t *testing.T) {
	t.Setenv("GITLAB_CI", "")
	t.Setenv("ROLE_ARN", "arn:aws:iam::111111111111:role/env")
	t.Setenv("AWS_ID_TOKEN", "env-token")

	cfg, err := Resolve(Flags{
		RoleARN:          "arn:aws:iam::222222222222:role/flag",
		WebIdentityToken: "flag-token",
		RoleSessionName:  "custom-session",
		Region:           "ap-northeast-1",
		DurationSeconds:  1800,
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if cfg.RoleARN != "arn:aws:iam::222222222222:role/flag" {
		t.Fatalf("RoleARN = %q", cfg.RoleARN)
	}
	if cfg.WebIdentityToken != "flag-token" {
		t.Fatalf("WebIdentityToken = %q", cfg.WebIdentityToken)
	}
	if cfg.RoleSessionName != "custom-session" {
		t.Fatalf("RoleSessionName = %q", cfg.RoleSessionName)
	}
	if cfg.Region != "ap-northeast-1" {
		t.Fatalf("Region = %q", cfg.Region)
	}
	if cfg.DurationSeconds != 1800 {
		t.Fatalf("DurationSeconds = %d", cfg.DurationSeconds)
	}
}
