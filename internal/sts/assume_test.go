package sts

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	ststypes "github.com/aws/aws-sdk-go-v2/service/sts/types"

	appconfig "github.com/ixbox/arw2i/internal/config"
)

type mockSTSClient struct {
	input *sts.AssumeRoleWithWebIdentityInput
}

func (m *mockSTSClient) AssumeRoleWithWebIdentity(_ context.Context, input *sts.AssumeRoleWithWebIdentityInput, _ ...func(*sts.Options)) (*sts.AssumeRoleWithWebIdentityOutput, error) {
	m.input = input
	expiration := time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC)
	return &sts.AssumeRoleWithWebIdentityOutput{
		Credentials: &ststypes.Credentials{
			AccessKeyId:     aws.String("AKIAEXAMPLE"),
			SecretAccessKey: aws.String("secret"),
			SessionToken:    aws.String("token"),
			Expiration:      &expiration,
		},
	}, nil
}

func TestAssumeRoleWithWebIdentityUsesConfig(t *testing.T) {
	t.Parallel()

	mock := &mockSTSClient{}
	cfg := appconfig.Config{
		RoleARN:          "arn:aws:iam::123456789012:role/example",
		WebIdentityToken: "jwt-token",
		RoleSessionName:  "ci-42",
		Region:           "ap-northeast-1",
		DurationSeconds:  1800,
	}

	got, err := assumeRoleWithWebIdentity(context.Background(), cfg, mock)
	if err != nil {
		t.Fatalf("assumeRoleWithWebIdentity() error = %v", err)
	}

	if aws.ToString(mock.input.RoleArn) != cfg.RoleARN {
		t.Fatalf("RoleArn = %q", aws.ToString(mock.input.RoleArn))
	}
	if aws.ToString(mock.input.WebIdentityToken) != cfg.WebIdentityToken {
		t.Fatalf("WebIdentityToken = %q", aws.ToString(mock.input.WebIdentityToken))
	}
	if aws.ToString(mock.input.RoleSessionName) != cfg.RoleSessionName {
		t.Fatalf("RoleSessionName = %q", aws.ToString(mock.input.RoleSessionName))
	}
	if aws.ToInt32(mock.input.DurationSeconds) != cfg.DurationSeconds {
		t.Fatalf("DurationSeconds = %d", aws.ToInt32(mock.input.DurationSeconds))
	}
	if got.AccessKeyID != "AKIAEXAMPLE" {
		t.Fatalf("AccessKeyID = %q", got.AccessKeyID)
	}
}
