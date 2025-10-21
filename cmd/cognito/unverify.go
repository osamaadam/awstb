package cognito

import (
	"context"
	"fmt"

	"github.com/osamaadam/awstb/cmd"
	awscognito "github.com/osamaadam/awstb/internal/aws/cognito"
"github.com/osamaadam/awstb/internal/aws"
	"github.com/osamaadam/awstb/internal/ui"
	"github.com/spf13/cobra"
)

func unverifyCmd() *cobra.Command {
	var userPoolID string
	var username string
	var unverifyEmail bool
	var unverifyPhone bool

	cmd := &cobra.Command{
		Use:   "unverify",
		Short: "Unverify user email and/or phone number (admin operation)",
		Long: `Unverify a user's email address and/or phone number in AWS Cognito User Pool.
This is an administrative operation that marks the attributes as unverified, requiring
the user to complete the verification process again.

If --pool-id is not provided, an interactive selector will display available user pools.`,
		Example: `  awstb cognito unverify --pool-id us-east-1_ABC123 --username a1b2c3d4-e5f6-7890-abcd-ef1234567890 --email --phone
  awstb cognito unverify --username a1b2c3d4-e5f6-7890-abcd-ef1234567890 --email
  awstb cognito unverify --username a1b2c3d4-e5f6-7890-abcd-ef1234567890 --phone`,
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			return runUnverify(userPoolID, username, unverifyEmail, unverifyPhone)
		},
	}

	cmd.Flags().StringVar(&userPoolID, "pool-id", "", "Cognito User Pool ID (optional - interactive selection if not provided)")
	cmd.Flags().StringVar(&username, "username", "", "Username or email of the user (required)")
	cmd.Flags().BoolVar(&unverifyEmail, "email", false, "Unverify email address")
	cmd.Flags().BoolVar(&unverifyPhone, "phone", false, "Unverify phone number")

	cmd.MarkFlagRequired("username")

	return cmd
}

func runUnverify(userPoolID, username string, unverifyEmail, unverifyPhone bool) error {
	if !unverifyEmail && !unverifyPhone {
		return fmt.Errorf("at least one of --email or --phone must be specified")
	}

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

	var unverified []string

	if unverifyEmail {
		if err := client.UpdateUserAttribute(ctx, userPoolID, username, "email_verified", "false"); err != nil {
			return fmt.Errorf("failed to unverify email: %w", err)
		}
		unverified = append(unverified, "email")
	}

	if unverifyPhone {
		if err := client.UpdateUserAttribute(ctx, userPoolID, username, "phone_number_verified", "false"); err != nil {
			return fmt.Errorf("failed to unverify phone: %w", err)
		}
		unverified = append(unverified, "phone number")
	}

	message := fmt.Sprintf("Unverified %s for user '%s' in pool '%s'",
		formatList(unverified), username, userPoolID)
	fmt.Printf("\n%s\n", ui.FormatSuccess(message))
	return nil
}
