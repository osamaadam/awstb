package cognito

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/osamaadam/awstb/internal/ui/selector"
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

// UserPool represents a Cognito User Pool
type UserPool struct {
	ID   string
	Name string
}

// ListUserPools retrieves all Cognito User Pools in the configured region
func ListUserPools(ctx context.Context, profile, region string) ([]UserPool, error) {
	cfg, err := loadAWSConfig(ctx, profile, region)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS configuration: %w", err)
	}

	client := cognitoidentityprovider.NewFromConfig(cfg)

	var userPools []UserPool
	var nextToken *string

	for {
		input := &cognitoidentityprovider.ListUserPoolsInput{
			MaxResults: aws.Int32(60),
			NextToken:  nextToken,
		}

		output, err := client.ListUserPools(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("failed to list user pools: %w", err)
		}

		for _, pool := range output.UserPools {
			if pool.Id != nil && pool.Name != nil {
				userPools = append(userPools, UserPool{
					ID:   *pool.Id,
					Name: *pool.Name,
				})
			}
		}

		if output.NextToken == nil {
			break
		}
		nextToken = output.NextToken
	}

	return userPools, nil
}

// SelectUserPool displays an interactive selector for choosing a Cognito User Pool
func SelectUserPool(ctx context.Context, profile, region string) (string, error) {
	pools, err := ListUserPools(ctx, profile, region)
	if err != nil {
		return "", err
	}

	if len(pools) == 0 {
		return "", fmt.Errorf("no user pools found in the region")
	}

	items := make([]selector.Item, len(pools))
	for i, pool := range pools {
		items[i] = selector.Item{
			ID:   pool.ID,
			Name: fmt.Sprintf("%s (%s)", pool.Name, pool.ID),
		}
	}

	return selector.Select("Select a Cognito User Pool", items)
}
