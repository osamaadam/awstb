package cognito

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
)

// UpdateUserAttribute updates a user attribute in Cognito with the specified value
func (c *Client) UpdateUserAttribute(ctx context.Context, userPoolID, username, attributeName, attributeValue string) error {
	client := cognitoidentityprovider.NewFromConfig(c.cfg)

	input := &cognitoidentityprovider.AdminUpdateUserAttributesInput{
		UserPoolId: aws.String(userPoolID),
		Username:   aws.String(username),
		UserAttributes: []types.AttributeType{
			{
				Name:  aws.String(attributeName),
				Value: aws.String(attributeValue),
			},
		},
	}

	_, err := client.AdminUpdateUserAttributes(ctx, input)
	if err != nil {
		return fmt.Errorf("AdminUpdateUserAttributes API call failed: %w", err)
	}

	return nil
}
