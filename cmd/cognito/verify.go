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

func verifyCmd() *cobra.Command {
	var userPoolID string
	var username string
	var verifyEmail bool
	var verifyPhone bool

	cmd := &cobra.Command{
		Use:   "verify",
		Short: "Verify user email and/or phone number (admin operation)",
		Long: `Verify a user's email address and/or phone number in AWS Cognito User Pool.
This is an administrative operation that marks the attributes as verified without requiring
the user to complete the verification process.

If --pool-id is not provided, an interactive selector will display available user pools.`,
		Example: `  awstb cognito verify --pool-id us-east-1_ABC123 --username a1b2c3d4-e5f6-7890-abcd-ef1234567890 --email --phone
  awstb cognito verify --username a1b2c3d4-e5f6-7890-abcd-ef1234567890 --email
  awstb cognito verify --username a1b2c3d4-e5f6-7890-abcd-ef1234567890 --phone`,
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			return runVerify(userPoolID, username, verifyEmail, verifyPhone)
		},
	}

	cmd.Flags().StringVar(&userPoolID, "pool-id", "", "Cognito User Pool ID (optional - interactive selection if not provided)")
	cmd.Flags().StringVar(&username, "username", "", "Username or email of the user (required)")
	cmd.Flags().BoolVar(&verifyEmail, "email", false, "Verify email address")
	cmd.Flags().BoolVar(&verifyPhone, "phone", false, "Verify phone number")

	cmd.MarkFlagRequired("username")

	return cmd
}

func runVerify(userPoolID, username string, verifyEmail, verifyPhone bool) error {
	if !verifyEmail && !verifyPhone {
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

	var verified []string

	if verifyEmail {
		if err := client.UpdateUserAttribute(ctx, userPoolID, username, "email_verified", "true"); err != nil {
			return fmt.Errorf("failed to verify email: %w", err)
		}
		verified = append(verified, "email")
	}

	if verifyPhone {
		if err := client.UpdateUserAttribute(ctx, userPoolID, username, "phone_number_verified", "true"); err != nil {
			return fmt.Errorf("failed to verify phone: %w", err)
		}
		verified = append(verified, "phone number")
	}

	message := fmt.Sprintf("Verified %s for user '%s' in pool '%s'",
		formatList(verified), username, userPoolID)
	fmt.Printf("\n%s\n", ui.FormatSuccess(message))
	return nil
}

func formatList(items []string) string {
	if len(items) == 0 {
		return ""
	}
	if len(items) == 1 {
		return items[0]
	}
	if len(items) == 2 {
		return items[0] + " and " + items[1]
	}
	last := items[len(items)-1]
	rest := items[:len(items)-1]
	result := ""
	for i, item := range rest {
		if i > 0 {
			result += ", "
		}
		result += item
	}
	return result + ", and " + last
}
