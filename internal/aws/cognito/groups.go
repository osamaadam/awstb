package cognito

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/osamaadam/awstb/internal/awsutil"
	"github.com/osamaadam/awstb/internal/ui/selector"
	"github.com/osamaadam/awstb/internal/ui/spinner"
)

// Group represents a Cognito User Pool Group
type Group struct {
	Name        string
	Description string
}

// ListGroups retrieves all groups in a Cognito User Pool
func (c *Client) ListGroups(ctx context.Context, userPoolID string) ([]Group, error) {
	client := cognitoidentityprovider.NewFromConfig(c.Cfg)

	fetchSpinner := spinner.NewSpinner("Fetching groups")
	fetchSpinner.Start()
	defer fetchSpinner.Done()

	var groups []Group
	err := awsutil.Paginate(ctx, func(token *string) (*string, error) {
		input := &cognitoidentityprovider.ListGroupsInput{
			UserPoolId: aws.String(userPoolID),
			Limit:      aws.Int32(60),
			NextToken:  token,
		}
		result, err := client.ListGroups(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("ListGroups API call failed: %w", err)
		}
		for _, group := range result.Groups {
			if group.GroupName != nil {
				g := Group{
					Name: *group.GroupName,
				}
				if group.Description != nil {
					g.Description = *group.Description
				}
				groups = append(groups, g)
			}
		}
		fetchSpinner.UpdateCount(len(groups))
		return result.NextToken, nil
	})
	if err != nil {
		return nil, err
	}
	return groups, nil
}

// ListUserGroups retrieves all groups a user belongs to
func (c *Client) ListUserGroups(ctx context.Context, userPoolID, username string) ([]Group, error) {
	client := cognitoidentityprovider.NewFromConfig(c.Cfg)

	fetchSpinner := spinner.NewSpinner("Fetching user groups")
	fetchSpinner.Start()
	defer fetchSpinner.Done()

	var groups []Group
	err := awsutil.Paginate(ctx, func(token *string) (*string, error) {
		input := &cognitoidentityprovider.AdminListGroupsForUserInput{
			UserPoolId: aws.String(userPoolID),
			Username:   aws.String(username),
			Limit:      aws.Int32(60),
			NextToken:  token,
		}
		result, err := client.AdminListGroupsForUser(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("AdminListGroupsForUser API call failed: %w", err)
		}
		for _, group := range result.Groups {
			if group.GroupName != nil {
				g := Group{
					Name: *group.GroupName,
				}
				if group.Description != nil {
					g.Description = *group.Description
				}
				groups = append(groups, g)
			}
		}
		fetchSpinner.UpdateCount(len(groups))
		return result.NextToken, nil
	})
	if err != nil {
		return nil, err
	}
	return groups, nil
}

// SelectGroups presents an interactive list of groups and returns the selected group names
func (c *Client) SelectGroups(ctx context.Context, userPoolID, username string) ([]string, error) {
	groups, err := c.ListGroups(ctx, userPoolID)
	if err != nil {
		return nil, err
	}

	if len(groups) == 0 {
		return nil, fmt.Errorf("no groups found in the user pool")
	}

	userGroups, err := c.ListUserGroups(ctx, userPoolID, username)
	if err != nil {
		return nil, err
	}

	userGroupMap := make(map[string]bool)
	for _, group := range userGroups {
		userGroupMap[group.Name] = true
	}

	var items []selector.Item
	for _, group := range groups {
		if userGroupMap[group.Name] {
			continue
		}
		displayName := group.Name
		if group.Description != "" {
			displayName = fmt.Sprintf("%s (%s)", group.Name, group.Description)
		}
		items = append(items, selector.Item{
			ID:   group.Name,
			Name: displayName,
		})
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("user is already a member of all groups")
	}

	selectedGroups, err := selector.SelectMultiple("Select Groups", items)
	if err != nil {
		return nil, fmt.Errorf("group selection failed: %w", err)
	}

	return selectedGroups, nil
}

// SelectUserGroups presents an interactive list of user's groups and returns the selected group names
func (c *Client) SelectUserGroups(ctx context.Context, userPoolID, username string) ([]string, error) {
	groups, err := c.ListUserGroups(ctx, userPoolID, username)
	if err != nil {
		return nil, err
	}

	if len(groups) == 0 {
		return nil, fmt.Errorf("user is not a member of any groups")
	}

	var items []selector.Item
	for _, group := range groups {
		displayName := group.Name
		if group.Description != "" {
			displayName = fmt.Sprintf("%s (%s)", group.Name, group.Description)
		}
		items = append(items, selector.Item{
			ID:   group.Name,
			Name: displayName,
		})
	}

	selectedGroups, err := selector.SelectMultiple("Select Groups to Remove", items)
	if err != nil {
		return nil, fmt.Errorf("group selection failed: %w", err)
	}

	return selectedGroups, nil
}

// AddUserToGroups adds a user to multiple groups
func (c *Client) AddUserToGroups(ctx context.Context, userPoolID, username string, groups []string) error {
	client := cognitoidentityprovider.NewFromConfig(c.Cfg)

	type result struct {
		groupName string
		err       error
	}

	results := make(chan result, len(groups))

	for _, groupName := range groups {
		go func(name string) {
			input := &cognitoidentityprovider.AdminAddUserToGroupInput{
				UserPoolId: aws.String(userPoolID),
				Username:   aws.String(username),
				GroupName:  aws.String(name),
			}

			_, err := client.AdminAddUserToGroup(ctx, input)
			results <- result{groupName: name, err: err}
		}(groupName)
	}

	for i := 0; i < len(groups); i++ {
		res := <-results
		if res.err != nil {
			if findAPIErrorCode(res.err) == "ResourceNotFoundException" {
				fmt.Fprintf(os.Stderr, "warning: group %s not found in target pool, skipping\n", res.groupName)
				continue
			}
			return fmt.Errorf("failed to add user to group %s: %w", res.groupName, res.err)
		}
	}

	return nil
}

// RemoveUserFromGroups removes a user from multiple groups
func (c *Client) RemoveUserFromGroups(ctx context.Context, userPoolID, username string, groups []string) error {
	client := cognitoidentityprovider.NewFromConfig(c.Cfg)

	type result struct {
		groupName string
		err       error
	}

	results := make(chan result, len(groups))

	for _, groupName := range groups {
		go func(name string) {
			input := &cognitoidentityprovider.AdminRemoveUserFromGroupInput{
				UserPoolId: aws.String(userPoolID),
				Username:   aws.String(username),
				GroupName:  aws.String(name),
			}

			_, err := client.AdminRemoveUserFromGroup(ctx, input)
			results <- result{groupName: name, err: err}
		}(groupName)
	}

	for i := 0; i < len(groups); i++ {
		res := <-results
		if res.err != nil {
			return fmt.Errorf("failed to remove user from group %s: %w", res.groupName, res.err)
		}
	}

	return nil
}
