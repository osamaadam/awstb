package cognito

import (
	"context"
	"fmt"
	"strings"

	"github.com/osamaadam/awstb/cmd"
	awscognito "github.com/osamaadam/awstb/internal/aws/cognito"
"github.com/osamaadam/awstb/internal/aws"
	"github.com/osamaadam/awstb/internal/ui"
	"github.com/spf13/cobra"
)

func addToGroupsCmd() *cobra.Command {
	var userPoolID string
	var username string
	var groupsFlag string

	cmd := &cobra.Command{
		Use:   "add-group",
		Short: "Add a user to one or more groups (admin operation)",
		Long: `Add a user to one or more groups in AWS Cognito User Pool.
This is an administrative operation that adds the user to the specified groups.

If --pool-id is not provided, an interactive selector will display available user pools.
If --groups is not provided, an interactive multi-select will display all available groups.`,
		Example: `  awstb cognito add-group --pool-id us-east-1_ABC123 --username user@example.com --groups "Admins,Users,Developers"
  awstb cognito add-group --username user@example.com --groups "Admins"
  awstb cognito add-group --username user@example.com`,
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			return runAddToGroups(userPoolID, username, groupsFlag)
		},
	}

	cmd.Flags().StringVar(&userPoolID, "pool-id", "", "Cognito User Pool ID (optional - interactive selection if not provided)")
	cmd.Flags().StringVar(&username, "username", "", "Username or email of the user (required)")
	cmd.Flags().StringVar(&groupsFlag, "groups", "", "Comma-separated list of group names (optional - interactive selection if not provided)")

	cmd.MarkFlagRequired("username")

	return cmd
}

func runAddToGroups(userPoolID, username, groupsFlag string) error {
	userPoolID, err := getOrSelectUserPool(userPoolID)
	if err != nil {
		return err
	}

	ctx := context.Background()
	profile := cmd.GetAWSProfile()
	region := cmd.GetAWSRegion()

	awsClient, err := aws.NewClient(ctx, profile, region)
if err != nil {
return fmt.Errorf("failed to create AWS client: %w", err)
}

client := &awscognito.Client{Client: awsClient}
	if err != nil {
		return fmt.Errorf("failed to create Cognito client: %w", err)
	}

	var groups []string
	if groupsFlag != "" {
		groups = strings.Split(groupsFlag, ",")
		for i, group := range groups {
			groups[i] = strings.TrimSpace(group)
		}
	} else {
		selectedGroups, err := client.SelectGroups(ctx, userPoolID, username)
		if err != nil {
			return fmt.Errorf("failed to select groups: %w", err)
		}
		groups = selectedGroups
		fmt.Printf("Selected groups: %s\n\n", strings.Join(groups, ", "))
	}

	if len(groups) == 0 {
		return fmt.Errorf("no groups specified")
	}

	if err := client.AddUserToGroups(ctx, userPoolID, username, groups); err != nil {
		return fmt.Errorf("failed to add user to groups: %w", err)
	}

	groupList := strings.Join(groups, ", ")
	message := fmt.Sprintf("Added user '%s' to group(s): %s", username, groupList)
	fmt.Printf("\n%s\n", ui.FormatSuccess(message))
	return nil
}
