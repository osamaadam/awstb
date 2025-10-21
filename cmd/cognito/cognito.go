package cognito

import (
	"context"
	"fmt"

	"github.com/osamaadam/awstb/cmd"
	"github.com/osamaadam/awstb/internal/aws"
	awscognito "github.com/osamaadam/awstb/internal/aws/cognito"
	"github.com/spf13/cobra"
)

// NewCognitoCmd creates and returns the cognito command group
func NewCognitoCmd() *cobra.Command {
	cognitoCmd := &cobra.Command{
		Use:   "cognito",
		Short: "Manage AWS Cognito operations",
		Long:  `Perform various AWS Cognito operations like setting passwords, managing users, and more.`,
	}

	cognitoCmd.AddCommand(setPasswordCmd())
	cognitoCmd.AddCommand(verifyCmd())
	cognitoCmd.AddCommand(unverifyCmd())
	cognitoCmd.AddCommand(addToGroupsCmd())
	cognitoCmd.AddCommand(removeFromGroupsCmd())
	cognitoCmd.AddCommand(exportCmd())
	cognitoCmd.AddCommand(importCmd())

	return cognitoCmd
}

// getOrSelectUserPool returns the pool ID if provided, otherwise prompts for selection
func getOrSelectUserPool(userPoolID string) (string, error) {
	if userPoolID != "" {
		return userPoolID, nil
	}

	ctx := context.Background()
	profile := cmd.GetAWSProfile()
	region := cmd.GetAWSRegion()

	awsClient, err := aws.NewClient(ctx, profile, region)
	if err != nil {
		return "", fmt.Errorf("failed to create AWS client: %w", err)
	}

	client := &awscognito.Client{Client: awsClient}

	selectedPoolID, err := client.SelectUserPool(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to select user pool: %w", err)
	}

	fmt.Printf("Selected pool: %s\n\n", selectedPoolID)
	return selectedPoolID, nil
}
