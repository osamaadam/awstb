package cognito

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/osamaadam/awstb/internal/awsutil"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/aws/smithy-go"
	"github.com/osamaadam/awstb/internal/ui/progress"
	"github.com/osamaadam/awstb/internal/ui/spinner"
	"golang.org/x/time/rate"
)

const (
	cognitoRateLimit      = 10
	cognitoRateLimitEvery = 100 * time.Millisecond
)

var cognitoUsernameLikePattern = regexp.MustCompile(`^[\p{L}\p{M}\p{S}\p{N}\p{P}]+$`)

type User struct {
	Username   string            `json:"username"`
	Attributes map[string]string `json:"attributes"`
	Groups     []string          `json:"groups"`
	Enabled    bool              `json:"enabled"`
	UserStatus string            `json:"user_status"`
}

type importOutcome uint8

const (
	importCreated   importOutcome = iota + 1
	importUpdated
	importRecreated
)

type emailImportReport struct {
	Requested int
	Matched   int
	Created   int
	Updated   int
	Recreated int
	Skipped   int
	Failed    int
}

func (r *emailImportReport) record(outcome importOutcome) {
	switch outcome {
	case importCreated:
		r.Created++
	case importUpdated:
		r.Updated++
	case importRecreated:
		r.Recreated++
	}
}

type cognitoIdentity struct {
	UserID       string `json:"userId"`
	ProviderName string `json:"providerName"`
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
		if err := c.createImportedUser(ctx, client, limiter, userPoolID, user); err != nil {
			return fmt.Errorf("failed to import user %s: %w", user.Username, err)
		}

		tracker.Update(i+1, len(users))
	}

	return nil
}

func (c *Client) ImportUsersByEmail(ctx context.Context, userPoolID string, reader io.Reader, targetEmails map[string]struct{}, dryRun, allowRecreate, continueOnError bool) error {
	users, err := parseUsersFromReader(reader)
	if err != nil {
		return err
	}

	if len(users) == 0 {
		return nil
	}

	filteredUsers, missingEmails, err := filterUsersByEmails(users, targetEmails)
	if err != nil {
		return err
	}

	report := emailImportReport{
		Requested: len(targetEmails),
		Matched:   len(filteredUsers),
		Skipped:   len(missingEmails),
	}

	if len(filteredUsers) == 0 {
		printEmailImportSummary(report, dryRun)
		return nil
	}

	if dryRun {
		planReport, err := c.planEmailImport(ctx, userPoolID, filteredUsers, allowRecreate)
		if err != nil {
			return err
		}
		planReport.Requested = report.Requested
		planReport.Skipped = report.Skipped
		printEmailImportSummary(planReport, true)
		return nil
	}

	client := cognitoidentityprovider.NewFromConfig(c.Cfg)
	limiter := rate.NewLimiter(rate.Every(cognitoRateLimitEvery), cognitoRateLimit)

	for _, user := range filteredUsers {
		destinationUsername, err := c.findUniqueUsernameByEmail(ctx, userPoolID, user.Email)
		if err != nil {
			report.Failed++
			if !continueOnError {
				return err
			}
			fmt.Fprintf(os.Stderr, "Failed resolving destination user for %s: %v\n", user.Email, err)
			continue
		}

		var outcome importOutcome
		switch destinationUsername {
		case "":
			outcome, err = c.importUserNoDestination(ctx, client, limiter, userPoolID, user)
		case user.User.Username:
			outcome, err = c.importUserSameDestination(ctx, userPoolID, destinationUsername, user)
		default:
			outcome, err = c.importUserDifferentDestination(ctx, client, limiter, userPoolID, destinationUsername, user, allowRecreate)
		}
		if err != nil {
			report.Failed++
			if !continueOnError {
				return err
			}
			fmt.Fprintf(os.Stderr, "%v\n", err)
			continue
		}
		report.record(outcome)
	}

	printEmailImportSummary(report, false)

	if report.Failed > 0 {
		return fmt.Errorf("targeted import completed with %d failures", report.Failed)
	}

	return nil
}

type selectedUser struct {
	Email string
	User  User
}

func parseUsersFromReader(reader io.Reader) ([]User, error) {
	var users []User
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		var user User
		if err := json.Unmarshal(scanner.Bytes(), &user); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
		users = append(users, user)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading input: %w", err)
	}

	return users, nil
}

func filterUsersByEmails(users []User, targetEmails map[string]struct{}) ([]selectedUser, []string, error) {
	index := make(map[string]User)
	for _, user := range users {
		email := normalizeCognitoEmail(user.Attributes["email"])
		if email == "" {
			continue
		}

		index[email] = user
	}

	selected := make([]selectedUser, 0, len(targetEmails))
	missing := make([]string, 0)

	for email := range targetEmails {
		user, ok := index[email]
		if !ok {
			missing = append(missing, email)
			continue
		}
		selected = append(selected, selectedUser{Email: email, User: user})
	}

	sort.Slice(selected, func(i, j int) bool {
		return selected[i].Email < selected[j].Email
	})
	sort.Strings(missing)

	return selected, missing, nil
}

func (c *Client) planEmailImport(ctx context.Context, userPoolID string, users []selectedUser, allowRecreate bool) (emailImportReport, error) {
	report := emailImportReport{
		Matched: len(users),
	}

	for _, user := range users {
		destinationUsername, err := c.findUniqueUsernameByEmail(ctx, userPoolID, user.Email)
		if err != nil {
			report.Failed++
			return report, err
		}

		outcome, err := classifyImportAction(destinationUsername, user.User.Username, user.Email, allowRecreate)
		if err != nil {
			report.Failed++
			return report, err
		}
		report.record(outcome)
	}

	return report, nil
}

func classifyImportAction(destinationUsername, sourceUsername, email string, allowRecreate bool) (importOutcome, error) {
	switch destinationUsername {
	case "":
		return importCreated, nil
	case sourceUsername:
		return importUpdated, nil
	default:
		if !allowRecreate {
			return 0, fmt.Errorf("recreate required for email %s (destination username %s, source username %s); rerun with --allow-recreate", email, destinationUsername, sourceUsername)
		}
		return importRecreated, nil
	}
}

func (c *Client) importUserNoDestination(ctx context.Context, client *cognitoidentityprovider.Client, limiter *rate.Limiter, userPoolID string, user selectedUser) (importOutcome, error) {
	existingEmail, exists, err := c.findUserEmailByUsername(ctx, userPoolID, user.User.Username)
	if err != nil {
		return 0, err
	}

	if exists {
		normalizedExisting := normalizeCognitoEmail(existingEmail)
		if normalizedExisting != "" && normalizedExisting != user.Email {
			return 0, fmt.Errorf("username %s already exists for different email %s", user.User.Username, existingEmail)
		}
		if err := c.updateImportedUser(ctx, userPoolID, user.User.Username, user.User); err != nil {
			return 0, fmt.Errorf("failed to update existing username %s: %w", user.User.Username, err)
		}
		return importUpdated, nil
	}

	return c.createOrFallbackUpdate(ctx, client, limiter, userPoolID, user)
}

func (c *Client) createOrFallbackUpdate(ctx context.Context, client *cognitoidentityprovider.Client, limiter *rate.Limiter, userPoolID string, user selectedUser) (importOutcome, error) {
	err := c.createImportedUser(ctx, client, limiter, userPoolID, user.User)
	if err == nil {
		return importCreated, nil
	}
	if !isUsernameExistsError(err) {
		return 0, fmt.Errorf("failed to create user %s: %w", user.User.Username, err)
	}

	updateErr := c.updateImportedUser(ctx, userPoolID, user.User.Username, user.User)
	if updateErr == nil {
		return importUpdated, nil
	}
	if !isUserNotFoundError(updateErr) {
		return 0, fmt.Errorf("username %s exists but update fallback failed: %w", user.User.Username, updateErr)
	}

	time.Sleep(2 * time.Second)
	retryErr := c.createImportedUser(ctx, client, limiter, userPoolID, user.User)
	if retryErr != nil {
		return 0, fmt.Errorf("username %s had create/update race; retry create failed: %w", user.User.Username, retryErr)
	}
	return importCreated, nil
}

func (c *Client) importUserSameDestination(ctx context.Context, userPoolID, destinationUsername string, user selectedUser) (importOutcome, error) {
	if err := c.updateImportedUser(ctx, userPoolID, destinationUsername, user.User); err != nil {
		return 0, fmt.Errorf("failed to update user %s: %w", destinationUsername, err)
	}
	return importUpdated, nil
}

func (c *Client) importUserDifferentDestination(ctx context.Context, client *cognitoidentityprovider.Client, limiter *rate.Limiter, userPoolID, destinationUsername string, user selectedUser, allowRecreate bool) (importOutcome, error) {
	if !allowRecreate {
		return 0, fmt.Errorf("recreate required for email %s (destination username %s, source username %s); rerun with --allow-recreate", user.Email, destinationUsername, user.User.Username)
	}
	if err := c.recreateImportedUser(ctx, client, limiter, userPoolID, destinationUsername, user.User); err != nil {
		return 0, fmt.Errorf("failed to recreate user for email %s: %w", user.Email, err)
	}
	return importRecreated, nil
}

func (c *Client) findUniqueUsernameByEmail(ctx context.Context, userPoolID, email string) (string, error) {
	client := cognitoidentityprovider.NewFromConfig(c.Cfg)
	normalized := normalizeCognitoEmail(email)
	if normalized == "" {
		return "", fmt.Errorf("email is required")
	}

	filter := fmt.Sprintf("email = \"%s\"", normalized)

	var usernames []string
	var token *string
	for {
		input := &cognitoidentityprovider.ListUsersInput{
			UserPoolId:      aws.String(userPoolID),
			Filter:          aws.String(filter),
			Limit:           aws.Int32(60),
			PaginationToken: token,
		}

		output, err := client.ListUsers(ctx, input)
		if err != nil {
			return "", fmt.Errorf("failed listing users for email %s: %w", normalized, err)
		}

		for _, user := range output.Users {
			if user.Username != nil {
				usernames = append(usernames, *user.Username)
			}
		}

		if output.PaginationToken == nil {
			break
		}
		token = output.PaginationToken
	}

	if len(usernames) == 0 {
		return "", nil
	}

	return usernames[len(usernames)-1], nil
}

func (c *Client) createImportedUser(ctx context.Context, client *cognitoidentityprovider.Client, limiter *rate.Limiter, userPoolID string, user User) error {
	const maxRetries = 5
	backoff := func(attempt int) time.Duration {
		return time.Duration(1<<uint(attempt)) * time.Second
	}

	username := sanitizeUsername(user.Username)
	if username == "" {
		return fmt.Errorf("source username is empty after sanitization")
	}

	attrs := mapToAttributeTypes(user.Attributes)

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
			Username:               aws.String(username),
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
		return fmt.Errorf("failed to create user %s after %d attempts: %w", username, maxRetries, lastErr)
	}

	if err := c.applyUserStatus(ctx, userPoolID, username, user.Enabled); err != nil {
		return err
	}

	if len(user.Groups) > 0 {
		if err := c.AddUserToGroups(ctx, userPoolID, username, user.Groups); err != nil {
			return fmt.Errorf("failed to add user %s to groups: %w", username, err)
		}
	}

	if err := c.linkImportedIdentities(ctx, userPoolID, username, user.Attributes); err != nil {
		return err
	}

	return nil
}

func (c *Client) updateImportedUser(ctx context.Context, userPoolID, username string, user User) error {
	client := cognitoidentityprovider.NewFromConfig(c.Cfg)

	attributes := mapToAttributeTypes(user.Attributes)
	if len(attributes) > 0 {
		input := &cognitoidentityprovider.AdminUpdateUserAttributesInput{
			UserPoolId:     aws.String(userPoolID),
			Username:       aws.String(username),
			UserAttributes: attributes,
		}
		if _, err := client.AdminUpdateUserAttributes(ctx, input); err != nil {
			return fmt.Errorf("failed to update attributes for user %s: %w", username, err)
		}
	}

	if err := c.applyUserStatus(ctx, userPoolID, username, user.Enabled); err != nil {
		return err
	}

	if err := c.syncUserGroups(ctx, userPoolID, username, user.Groups); err != nil {
		return err
	}

	if err := c.linkImportedIdentities(ctx, userPoolID, username, user.Attributes); err != nil {
		return err
	}

	return nil
}

func (c *Client) recreateImportedUser(ctx context.Context, client *cognitoidentityprovider.Client, limiter *rate.Limiter, userPoolID, existingUsername string, user User) error {
	deleteInput := &cognitoidentityprovider.AdminDeleteUserInput{
		UserPoolId: aws.String(userPoolID),
		Username:   aws.String(existingUsername),
	}

	if _, err := client.AdminDeleteUser(ctx, deleteInput); err != nil {
		return fmt.Errorf("failed to delete existing user %s: %w", existingUsername, err)
	}

	if err := c.createImportedUser(ctx, client, limiter, userPoolID, user); err != nil {
		return err
	}

	return nil
}

func (c *Client) syncUserGroups(ctx context.Context, userPoolID, username string, desiredGroups []string) error {
	currentGroups, err := c.ListUserGroups(ctx, userPoolID, username)
	if err != nil {
		return fmt.Errorf("failed listing groups for user %s: %w", username, err)
	}

	desiredSet := make(map[string]struct{}, len(desiredGroups))
	for _, group := range desiredGroups {
		desiredSet[group] = struct{}{}
	}

	currentSet := make(map[string]struct{}, len(currentGroups))
	for _, group := range currentGroups {
		currentSet[group.Name] = struct{}{}
	}

	var toAdd []string
	for group := range desiredSet {
		if _, ok := currentSet[group]; !ok {
			toAdd = append(toAdd, group)
		}
	}

	var toRemove []string
	for group := range currentSet {
		if _, ok := desiredSet[group]; !ok {
			toRemove = append(toRemove, group)
		}
	}

	type opResult struct{ err error }
	addCh := make(chan opResult, 1)
	removeCh := make(chan opResult, 1)

	go func() {
		if len(toAdd) > 0 {
			addCh <- opResult{err: c.AddUserToGroups(ctx, userPoolID, username, toAdd)}
		} else {
			addCh <- opResult{}
		}
	}()

	go func() {
		if len(toRemove) > 0 {
			removeCh <- opResult{err: c.RemoveUserFromGroups(ctx, userPoolID, username, toRemove)}
		} else {
			removeCh <- opResult{}
		}
	}()

	if res := <-addCh; res.err != nil {
		return res.err
	}
	if res := <-removeCh; res.err != nil {
		return res.err
	}

	return nil
}

func (c *Client) applyUserStatus(ctx context.Context, userPoolID, username string, enabled bool) error {
	client := cognitoidentityprovider.NewFromConfig(c.Cfg)

	if enabled {
		input := &cognitoidentityprovider.AdminEnableUserInput{
			UserPoolId: aws.String(userPoolID),
			Username:   aws.String(username),
		}
		if _, err := client.AdminEnableUser(ctx, input); err != nil {
			return fmt.Errorf("failed to enable user %s: %w", username, err)
		}
		return nil
	}

	input := &cognitoidentityprovider.AdminDisableUserInput{
		UserPoolId: aws.String(userPoolID),
		Username:   aws.String(username),
	}
	if _, err := client.AdminDisableUser(ctx, input); err != nil {
		return fmt.Errorf("failed to disable user %s: %w", username, err)
	}

	return nil
}

func mapToAttributeTypes(attributes map[string]string) []types.AttributeType {
	result := make([]types.AttributeType, 0, len(attributes))
	for name, value := range attributes {
		if name == "sub" || name == "identities" {
			continue
		}

		if name == "preferred_username" {
			normalized := strings.TrimSpace(value)
			if normalized == "" || !cognitoUsernameLikePattern.MatchString(normalized) {
				continue
			}
			value = normalized
		}

		result = append(result, types.AttributeType{
			Name:  aws.String(name),
			Value: aws.String(value),
		})
	}
	return result
}

func (c *Client) linkImportedIdentities(ctx context.Context, userPoolID, username string, attributes map[string]string) error {
	identitiesRaw := strings.TrimSpace(attributes["identities"])
	if identitiesRaw == "" || identitiesRaw == "[]" {
		return nil
	}

	var identities []cognitoIdentity
	if err := json.Unmarshal([]byte(identitiesRaw), &identities); err != nil {
		return fmt.Errorf("failed parsing identities for user %s: %w", username, err)
	}

	if len(identities) == 0 {
		return nil
	}

	client := cognitoidentityprovider.NewFromConfig(c.Cfg)

	for _, identity := range identities {
		providerName := strings.TrimSpace(identity.ProviderName)
		providerUserID := strings.TrimSpace(identity.UserID)
		if providerName == "" || providerUserID == "" {
			continue
		}

		input := &cognitoidentityprovider.AdminLinkProviderForUserInput{
			UserPoolId: aws.String(userPoolID),
			DestinationUser: &types.ProviderUserIdentifierType{
				ProviderName:           aws.String("Cognito"),
				ProviderAttributeName:  aws.String("Cognito_Subject"),
				ProviderAttributeValue: aws.String(username),
			},
			SourceUser: &types.ProviderUserIdentifierType{
				ProviderName:           aws.String(providerName),
				ProviderAttributeName:  aws.String("Cognito_Subject"),
				ProviderAttributeValue: aws.String(providerUserID),
			},
		}

		_, err := client.AdminLinkProviderForUser(ctx, input)
		if err != nil {
			if isAlreadyLinkedError(err) {
				continue
			}
			return fmt.Errorf("failed to link identity %s/%s for user %s: %w", providerName, providerUserID, username, err)
		}
	}

	return nil
}

func isAlreadyLinkedError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "already linked") || strings.Contains(msg, "already found") || strings.Contains(msg, "already exists")
}

func printEmailImportSummary(report emailImportReport, dryRun bool) {
	mode := "applied"
	if dryRun {
		mode = "dry-run"
	}

	fmt.Fprintf(os.Stderr, "\nTargeted import summary (%s):\n", mode)
	fmt.Fprintf(os.Stderr, "  requested emails: %d\n", report.Requested)
	fmt.Fprintf(os.Stderr, "  matched in source: %d\n", report.Matched)
	fmt.Fprintf(os.Stderr, "  created: %d\n", report.Created)
	fmt.Fprintf(os.Stderr, "  updated: %d\n", report.Updated)
	fmt.Fprintf(os.Stderr, "  recreated: %d\n", report.Recreated)
	fmt.Fprintf(os.Stderr, "  skipped (not in source): %d\n", report.Skipped)
	fmt.Fprintf(os.Stderr, "  failed: %d\n", report.Failed)
}

func normalizeCognitoEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func findAPIErrorCode(err error) string {
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		return apiErr.ErrorCode()
	}
	return ""
}

func isUsernameExistsError(err error) bool {
	return findAPIErrorCode(err) == "UsernameExistsException"
}

func isUserNotFoundError(err error) bool {
	return findAPIErrorCode(err) == "UserNotFoundException"
}

func (c *Client) findUserEmailByUsername(ctx context.Context, userPoolID, username string) (string, bool, error) {
	client := cognitoidentityprovider.NewFromConfig(c.Cfg)
	input := &cognitoidentityprovider.AdminGetUserInput{
		UserPoolId: aws.String(userPoolID),
		Username:   aws.String(username),
	}

	output, err := client.AdminGetUser(ctx, input)
	if err != nil {
		if isUserNotFoundError(err) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("failed to get user by username %s: %w", username, err)
	}

	for _, attr := range output.UserAttributes {
		if attr.Name != nil && *attr.Name == "email" && attr.Value != nil {
			return *attr.Value, true, nil
		}
	}

	return "", true, nil
}

func sanitizeUsername(username string) string {
	trimmed := strings.TrimSpace(username)
	if trimmed == "" {
		return ""
	}

	b := strings.Builder{}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}

	return b.String()
}
