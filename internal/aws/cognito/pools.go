package cognito

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/osamaadam/awstb/internal/awsutil"
	"github.com/osamaadam/awstb/internal/ui/selector"
	"github.com/osamaadam/awstb/internal/ui/spinner"
)

// UserPool represents a Cognito User Pool
type UserPool struct {
	ID   string
	Name string
}

// ListUserPools retrieves all Cognito User Pools in the configured region
func (c *Client) ListUserPools(ctx context.Context) ([]UserPool, error) {
	client := cognitoidentityprovider.NewFromConfig(c.Cfg)

	fetchSpinner := spinner.NewSpinner("Fetching user pools")
	fetchSpinner.Start()
	defer fetchSpinner.Done()

	var pools []UserPool
	err := awsutil.Paginate(ctx, func(token *string) (*string, error) {
		input := &cognitoidentityprovider.ListUserPoolsInput{
			MaxResults: aws.Int32(60),
			NextToken:  token,
		}
		result, err := client.ListUserPools(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("ListUserPools API call failed: %w", err)
		}
		for _, pool := range result.UserPools {
			if pool.Id != nil && pool.Name != nil {
				pools = append(pools, UserPool{
					ID:   *pool.Id,
					Name: fmt.Sprintf("%s (%s)", *pool.Name, *pool.Id),
				})
			}
		}
		fetchSpinner.UpdateCount(len(pools))
		return result.NextToken, nil
	})
	if err != nil {
		return nil, err
	}
	return pools, nil
}

// SelectUserPool presents an interactive list of user pools and returns the selected pool ID
func (c *Client) SelectUserPool(ctx context.Context) (string, error) {
	pools, err := c.ListUserPools(ctx)
	if err != nil {
		return "", err
	}

	if len(pools) == 0 {
		return "", fmt.Errorf("no user pools found in the configured region")
	}

	var items []selector.Item
	for _, pool := range pools {
		items = append(items, selector.Item{
			ID:   pool.ID,
			Name: pool.Name,
		})
	}

	selectedID, err := selector.Select("Select a User Pool", items)
	if err != nil {
		return "", fmt.Errorf("user pool selection failed: %w", err)
	}

	return selectedID, nil
}
