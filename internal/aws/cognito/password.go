package cognito

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
)

// SetAdminPassword sets a permanent password for a user in a Cognito User Pool.
// This is an administrative operation that bypasses the need for the user to
// change the password on first login.
func SetAdminPassword(ctx context.Context, userPoolID, username, password, profile, region string) error {
	cfg, err := loadAWSConfig(ctx, profile, region)
	if err != nil {
		return fmt.Errorf("failed to load AWS configuration: %w", err)
	}

	client := cognitoidentityprovider.NewFromConfig(cfg)

	input := &cognitoidentityprovider.AdminSetUserPasswordInput{
		UserPoolId: aws.String(userPoolID),
		Username:   aws.String(username),
		Password:   aws.String(password),
		Permanent:  true,
	}

	_, err = client.AdminSetUserPassword(ctx, input)
	if err != nil {
		return fmt.Errorf("AdminSetUserPassword API call failed: %w", err)
	}

	return nil
}

// loadAWSConfig loads AWS configuration with optional profile and region overrides
func loadAWSConfig(ctx context.Context, profile, region string) (aws.Config, error) {
	var opts []func(*config.LoadOptions) error

	if profile != "" {
		opts = append(opts, config.WithSharedConfigProfile(profile))
	}

	if region != "" {
		opts = append(opts, config.WithRegion(region))
	}

	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return aws.Config{}, err
	}

	return cfg, nil
}
