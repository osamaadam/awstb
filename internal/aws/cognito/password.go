package cognito

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
)

// SetAdminPassword sets a permanent password for a user in a Cognito User Pool
func (c *Client) SetAdminPassword(ctx context.Context, userPoolID, username, password string) error {
	client := cognitoidentityprovider.NewFromConfig(c.Cfg)

	input := &cognitoidentityprovider.AdminSetUserPasswordInput{
		UserPoolId: aws.String(userPoolID),
		Username:   aws.String(username),
		Password:   aws.String(password),
		Permanent:  true,
	}

	_, err := client.AdminSetUserPassword(ctx, input)
	if err != nil {
		return fmt.Errorf("AdminSetUserPassword API call failed: %w", err)
	}

	return nil
}
