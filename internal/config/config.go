package config

import (
	"fmt"
	"os"
	"strconv"
)

const (
	defaultDurationSeconds = 3600
	gitLabRunnerPrefix     = "GitLabRunner-"
)

type Flags struct {
	RoleARN             string
	WebIdentityToken    string
	RoleSessionName     string
	Region              string
	DurationSeconds     int
	WebIdentityTokenEnv string
}

type Config struct {
	RoleARN          string
	WebIdentityToken string
	RoleSessionName  string
	Region           string
	DurationSeconds  int32
}

func Resolve(flags Flags) (Config, error) {
	if !isGitLabCI() && !hasExplicitLocalConfig(flags) {
		return Config{}, fmt.Errorf("arw2i is for GitLab CI; set GITLAB_CI=true or pass --role-arn, --web-identity-token, and --role-session-name")
	}

	roleARN := firstNonEmpty(flags.RoleARN, os.Getenv("ROLE_ARN"))
	if roleARN == "" {
		return Config{}, fmt.Errorf("role-arn is required (flag --role-arn or env ROLE_ARN)")
	}

	tokenEnv := firstNonEmpty(flags.WebIdentityTokenEnv, "GITLAB_OIDC_TOKEN")
	webIdentityToken := firstNonEmpty(
		flags.WebIdentityToken,
		os.Getenv(tokenEnv),
		os.Getenv("GITLAB_OIDC_TOKEN"),
		os.Getenv("AWS_ID_TOKEN"),
	)
	if webIdentityToken == "" {
		return Config{}, fmt.Errorf("web-identity-token is required (flag --web-identity-token or env %s)", tokenEnv)
	}

	roleSessionName := firstNonEmpty(
		flags.RoleSessionName,
		os.Getenv("ROLE_SESSION_NAME"),
		os.Getenv("AWS_ROLE_SESSION_NAME"),
	)
	if roleSessionName == "" {
		var err error
		roleSessionName, err = defaultSessionName()
		if err != nil {
			return Config{}, err
		}
	}

	region := firstNonEmpty(flags.Region, os.Getenv("AWS_REGION"), os.Getenv("AWS_DEFAULT_REGION"))

	durationSeconds := flags.DurationSeconds
	if durationSeconds == 0 {
		if envDuration := os.Getenv("AWS_DURATION_SECONDS"); envDuration != "" {
			parsed, err := strconv.Atoi(envDuration)
			if err != nil {
				return Config{}, fmt.Errorf("invalid AWS_DURATION_SECONDS: %w", err)
			}
			durationSeconds = parsed
		}
	}
	if durationSeconds == 0 {
		durationSeconds = defaultDurationSeconds
	}

	return Config{
		RoleARN:          roleARN,
		WebIdentityToken: webIdentityToken,
		RoleSessionName:  roleSessionName,
		Region:           region,
		DurationSeconds:  int32(durationSeconds),
	}, nil
}

func defaultSessionName() (string, error) {
	projectID := os.Getenv("CI_PROJECT_ID")
	pipelineID := os.Getenv("CI_PIPELINE_ID")
	if projectID == "" || pipelineID == "" {
		return "", fmt.Errorf("role-session-name is required when CI_PROJECT_ID or CI_PIPELINE_ID is missing (set ROLE_SESSION_NAME or --role-session-name)")
	}
	return gitLabRunnerPrefix + projectID + "-" + pipelineID, nil
}

func hasExplicitLocalConfig(flags Flags) bool {
	return flags.RoleARN != "" && flags.WebIdentityToken != "" && flags.RoleSessionName != ""
}

func isGitLabCI() bool {
	return os.Getenv("GITLAB_CI") == "true"
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
