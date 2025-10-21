package cognito

import (
	"context"
	"fmt"
	"syscall"

	"github.com/osamaadam/awstb/cmd"
	awscognito "github.com/osamaadam/awstb/internal/aws/cognito"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func newSetPasswordCmd() *cobra.Command {
	var userPoolID string
	var username string

	cmd := &cobra.Command{
		Use:   "set-password",
		Short: "Set a permanent password for a Cognito user (admin operation)",
		Long: `Set a permanent password for a user in AWS Cognito User Pool.
This is an administrative operation that sets a permanent password without requiring
the user to change it on first login.`,
		Example: `  awstb cognito set-password --pool-id us-east-1_ABC123 --username a1b2c3d4-e5f6-7890-abcd-ef1234567890`,
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			return runSetPassword(userPoolID, username)
		},
	}

	cmd.Flags().StringVar(&userPoolID, "pool-id", "", "Cognito User Pool ID (required)")
	cmd.Flags().StringVar(&username, "username", "", "Username or email of the user (required)")

	cmd.MarkFlagRequired("pool-id")
	cmd.MarkFlagRequired("username")

	return cmd
}

func runSetPassword(userPoolID, username string) error {
	fmt.Print("Enter new password: ")
	passwordBytes, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("failed to read password: %w", err)
	}

	password := string(passwordBytes)
	if len(password) == 0 {
		return fmt.Errorf("password cannot be empty")
	}

	fmt.Print("Confirm password: ")
	confirmBytes, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("failed to read password confirmation: %w", err)
	}

	if string(confirmBytes) != password {
		return fmt.Errorf("passwords do not match")
	}

	ctx := context.Background()
	profile := cmd.GetAWSProfile()
	region := cmd.GetAWSRegion()

	if err := awscognito.SetAdminPassword(ctx, userPoolID, username, password, profile, region); err != nil {
		return fmt.Errorf("failed to set password: %w", err)
	}

	fmt.Printf("✓ Password successfully set for user '%s' in pool '%s'\n", username, userPoolID)
	return nil
}
