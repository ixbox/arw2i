package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/ixbox/arw2i/internal/config"
	"github.com/ixbox/arw2i/internal/credentials"
	"github.com/ixbox/arw2i/internal/sts"
)

const commandName = "arw2i"

const usage = `arw2i exchanges a GitLab CI OIDC token for temporary AWS credentials.

Designed for GitLab CI jobs. Flags are optional when GITLAB_CI=true.

GitLab CI variables:
  ROLE_ARN               IAM role ARN to assume
  GITLAB_OIDC_TOKEN      OIDC token from id_tokens (AWS_ID_TOKEN also accepted)
  ROLE_SESSION_NAME      Optional session name override
  AWS_ROLE_SESSION_NAME  Optional session name override
  AWS_REGION             Optional AWS region for STS
  AWS_DURATION_SECONDS   Optional session duration in seconds (default: 3600)

Default session name in GitLab CI:
  GitLabRunner-<CI_PROJECT_ID>-<CI_PIPELINE_ID>

Example .gitlab-ci.yml:
  id_tokens:
    GITLAB_OIDC_TOKEN:
      aud: sts.amazonaws.com
  before_script:
    - export $(arw2i)
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet(commandName, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var flags config.Flags
	var format string
	var outputFile string

	fs.StringVar(&flags.RoleARN, "role-arn", "", "IAM role ARN to assume")
	fs.StringVar(&flags.WebIdentityToken, "web-identity-token", "", "OIDC web identity token")
	fs.StringVar(&flags.RoleSessionName, "role-session-name", "", "STS role session name")
	fs.StringVar(&flags.Region, "region", "", "AWS region for STS")
	fs.IntVar(&flags.DurationSeconds, "duration-seconds", 0, "Session duration in seconds")
	fs.StringVar(&flags.WebIdentityTokenEnv, "web-identity-token-env", "", "Environment variable name for the OIDC token (default: GITLAB_OIDC_TOKEN)")
	fs.StringVar(&format, "format", "export", "Output format: export (for export $(arw2i)), dotenv, json")
	fs.StringVar(&outputFile, "file", "", "Write output to this file instead of stdout")

	fs.Usage = func() {
		fmt.Fprint(fs.Output(), usage)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	cfg, err := config.Resolve(flags)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	creds, err := sts.AssumeRoleWithWebIdentity(context.Background(), cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	output, err := renderOutput(format, creds)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	if outputFile != "" {
		if err := os.WriteFile(outputFile, []byte(output+"\n"), 0o600); err != nil {
			fmt.Fprintf(os.Stderr, "error: write output file: %v\n", err)
			return 1
		}
		return 0
	}

	fmt.Print(output)
	if !strings.HasSuffix(output, "\n") {
		fmt.Println()
	}
	return 0
}

func renderOutput(format string, creds credentials.Credentials) (string, error) {
	switch format {
	case "export":
		return credentials.FormatExport(creds), nil
	case "dotenv":
		return credentials.FormatDotenv(creds), nil
	case "json":
		return credentials.FormatJSON(creds)
	default:
		return "", fmt.Errorf("unsupported format %q (use export, dotenv, or json)", format)
	}
}
