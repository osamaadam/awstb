package cognito

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/osamaadam/awstb/internal/awsutil"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/osamaadam/awstb/internal/ui/progress"
	"github.com/osamaadam/awstb/internal/ui/spinner"
	"golang.org/x/time/rate"
)

const (
	cognitoRateLimit      = 10
	cognitoRateLimitEvery = 100 * time.Millisecond
)

type User struct {
	Username   string            `json:"username"`
	Attributes map[string]string `json:"attributes"`
	Groups     []string          `json:"groups"`
	Enabled    bool              `json:"enabled"`
	UserStatus string            `json:"user_status"`
}

func (c *Client) ExportUsers(ctx context.Context, userPoolID string, writer io.Writer) error {
	client := cognitoidentityprovider.NewFromConfig(c.Cfg)
	encoder := json.NewEncoder(writer)
	limiter := rate.NewLimiter(rate.Every(cognitoRateLimitEvery), cognitoRateLimit)

	fetchSpinner := spinner.NewSpinner("Fetching users")
	fetchSpinner.Start()

	var allUsers []types.UserType
	err := awsutil.Paginate(ctx, func(token *string) (*string, error) {
		if err := limiter.Wait(ctx); err != nil {
			fetchSpinner.Done()
			return nil, fmt.Errorf("rate limiter error: %w", err)
		}
		input := &cognitoidentityprovider.ListUsersInput{
			UserPoolId:      aws.String(userPoolID),
			Limit:           aws.Int32(60),
			PaginationToken: token,
		}
		result, err := client.ListUsers(ctx, input)
		if err != nil {
			fetchSpinner.Done()
			return nil, fmt.Errorf("ListUsers API call failed: %w", err)
		}
		allUsers = append(allUsers, result.Users...)
		fetchSpinner.UpdateCount(len(allUsers))
		return result.PaginationToken, nil
	})
	if err != nil {
		return err
	}

	fetchSpinner.Done()

	if len(allUsers) == 0 {
		fmt.Fprintln(os.Stderr, "No users found in pool")
		return nil
	}

	tracker := progress.NewProgressTracker(len(allUsers), "Exporting users")
	tracker.Start()
	defer tracker.Done()

	type userWithGroups struct {
		user   types.UserType
		groups []string
		err    error
	}

	resultsChan := make(chan userWithGroups, 1)

	for _, user := range allUsers {
		if user.Username == nil {
			continue
		}

		go func(u types.UserType) {
			if err := limiter.Wait(ctx); err != nil {
				resultsChan <- userWithGroups{user: u, err: err}
				return
			}

			groupsInput := &cognitoidentityprovider.AdminListGroupsForUserInput{
				UserPoolId: aws.String(userPoolID),
				Username:   u.Username,
				Limit:      aws.Int32(60),
			}

			var userGroups []string
			var groupNextToken *string

			for {
				groupsInput.NextToken = groupNextToken
				groupsResult, err := client.AdminListGroupsForUser(ctx, groupsInput)
				if err != nil {
					resultsChan <- userWithGroups{user: u, err: err}
					return
				}

				for _, group := range groupsResult.Groups {
					if group.GroupName != nil {
						userGroups = append(userGroups, *group.GroupName)
					}
				}

				if groupsResult.NextToken == nil {
					break
				}
				groupNextToken = groupsResult.NextToken
			}

			resultsChan <- userWithGroups{user: u, groups: userGroups}
		}(user)
	}

	completed := 0
	for i := 0; i < len(allUsers); i++ {
		res := <-resultsChan
		if res.err != nil {
			return fmt.Errorf("failed to get groups for user %s: %w", *res.user.Username, res.err)
		}

		if res.user.Username == nil {
			continue
		}

		exportUser := User{
			Username:   *res.user.Username,
			Attributes: make(map[string]string),
			Groups:     res.groups,
			Enabled:    res.user.Enabled,
		}

		if res.user.UserStatus != "" {
			exportUser.UserStatus = string(res.user.UserStatus)
		}

		for _, attr := range res.user.Attributes {
			if attr.Name != nil && attr.Value != nil {
				exportUser.Attributes[*attr.Name] = *attr.Value
			}
		}

		if err := encoder.Encode(exportUser); err != nil {
			return fmt.Errorf("failed to encode user %s: %w", *res.user.Username, err)
		}

		completed++
		tracker.Update(completed, len(allUsers))
	}

	return nil
}

func (c *Client) ImportUsers(ctx context.Context, userPoolID string, reader io.Reader) error {
	client := cognitoidentityprovider.NewFromConfig(c.Cfg)
	limiter := rate.NewLimiter(rate.Every(cognitoRateLimitEvery), cognitoRateLimit)

	const maxRetries = 5
	backoff := func(attempt int) time.Duration {
		return time.Duration(1<<uint(attempt)) * time.Second
	}

	var users []User
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		var user User
		if err := json.Unmarshal(scanner.Bytes(), &user); err != nil {
			return fmt.Errorf("failed to parse JSON: %w", err)
		}
		users = append(users, user)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading input: %w", err)
	}

	if len(users) == 0 {
		return nil
	}

	tracker := progress.NewProgressTracker(len(users), "Importing users")
	tracker.Start()
	defer tracker.Done()

	for i, user := range users {
		var attrs []types.AttributeType
		for name, value := range user.Attributes {
			attrs = append(attrs, types.AttributeType{
				Name:  aws.String(name),
				Value: aws.String(value),
			})
		}

		var lastErr error
		success := false
		for attempt := 0; attempt < maxRetries; attempt++ {
			if attempt > 0 {
				time.Sleep(backoff(attempt))
			}

			if err := limiter.Wait(ctx); err != nil {
				return fmt.Errorf("rate limiter error: %w", err)
			}

			createInput := &cognitoidentityprovider.AdminCreateUserInput{
				UserPoolId:             aws.String(userPoolID),
				Username:               aws.String(user.Username),
				UserAttributes:         attrs,
				MessageAction:          types.MessageActionTypeSuppress,
				DesiredDeliveryMediums: []types.DeliveryMediumType{},
			}

			_, err := client.AdminCreateUser(ctx, createInput)
			if err != nil {
				lastErr = err
				continue
			}

			success = true
			break
		}

		if !success {
			return fmt.Errorf("failed to create user %s after %d attempts: %w", user.Username, maxRetries, lastErr)
		}

		if !user.Enabled {
			disableInput := &cognitoidentityprovider.AdminDisableUserInput{
				UserPoolId: aws.String(userPoolID),
				Username:   aws.String(user.Username),
			}
			if _, err := client.AdminDisableUser(ctx, disableInput); err != nil {
				return fmt.Errorf("failed to disable user %s: %w", user.Username, err)
			}
		}

		if len(user.Groups) > 0 {
			if err := c.AddUserToGroups(ctx, userPoolID, user.Username, user.Groups); err != nil {
				return fmt.Errorf("failed to add user %s to groups: %w", user.Username, err)
			}
		}

		tracker.Update(i+1, len(users))
	}

	return nil
}
