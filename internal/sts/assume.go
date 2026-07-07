package sts

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	ststypes "github.com/aws/aws-sdk-go-v2/service/sts/types"

	appconfig "github.com/ixbox/arw2i/internal/config"
	"github.com/ixbox/arw2i/internal/credentials"
)

type Client interface {
	AssumeRoleWithWebIdentity(ctx context.Context, input *sts.AssumeRoleWithWebIdentityInput, optFns ...func(*sts.Options)) (*sts.AssumeRoleWithWebIdentityOutput, error)
}

func AssumeRoleWithWebIdentity(ctx context.Context, cfg appconfig.Config) (credentials.Credentials, error) {
	return assumeRoleWithWebIdentity(ctx, cfg, nil)
}

func assumeRoleWithWebIdentity(ctx context.Context, cfg appconfig.Config, client Client) (credentials.Credentials, error) {
	if client == nil {
		loadOpts := []func(*awsconfig.LoadOptions) error{}
		if cfg.Region != "" {
			loadOpts = append(loadOpts, awsconfig.WithRegion(cfg.Region))
		}

		awsCfg, err := awsconfig.LoadDefaultConfig(ctx, loadOpts...)
		if err != nil {
			return credentials.Credentials{}, fmt.Errorf("load aws config: %w", err)
		}
		client = sts.NewFromConfig(awsCfg)
	}

	output, err := client.AssumeRoleWithWebIdentity(ctx, &sts.AssumeRoleWithWebIdentityInput{
		RoleArn:          aws.String(cfg.RoleARN),
		RoleSessionName:  aws.String(cfg.RoleSessionName),
		WebIdentityToken: aws.String(cfg.WebIdentityToken),
		DurationSeconds:  aws.Int32(cfg.DurationSeconds),
	})
	if err != nil {
		return credentials.Credentials{}, fmt.Errorf("assume role with web identity: %w", err)
	}

	return mapCredentials(output.Credentials)
}

func mapCredentials(creds *ststypes.Credentials) (credentials.Credentials, error) {
	if creds == nil {
		return credentials.Credentials{}, fmt.Errorf("sts returned empty credentials")
	}
	if creds.AccessKeyId == nil || creds.SecretAccessKey == nil || creds.SessionToken == nil {
		return credentials.Credentials{}, fmt.Errorf("sts returned incomplete credentials")
	}

	result := credentials.Credentials{
		AccessKeyID:     aws.ToString(creds.AccessKeyId),
		SecretAccessKey: aws.ToString(creds.SecretAccessKey),
		SessionToken:    aws.ToString(creds.SessionToken),
	}
	if creds.Expiration != nil {
		result.Expiration = *creds.Expiration
	}
	return result, nil
}
