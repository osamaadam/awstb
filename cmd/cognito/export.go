package cognito

import (
	"context"
	"fmt"
	"os"

	"github.com/osamaadam/awstb/cmd"
	awscognito "github.com/osamaadam/awstb/internal/aws/cognito"
"github.com/osamaadam/awstb/internal/aws"
	"github.com/osamaadam/awstb/internal/ui"
	"github.com/spf13/cobra"
)

func exportCmd() *cobra.Command {
	var userPoolID string
	var filePath string

	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export all users from a Cognito User Pool to JSON Lines format",
		Long: `Export all users from a Cognito User Pool to a file in JSON Lines (JSONL) format.
Each line contains a complete user record including username, attributes, groups, and status.

If --pool-id is not provided, an interactive selector will display available user pools.`,
		Example: `  awstb cognito export --pool-id us-east-1_ABC123 --file users.jsonl
  awstb cognito export --file backup.jsonl`,
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			return runExport(userPoolID, filePath)
		},
	}

	cmd.Flags().StringVar(&userPoolID, "pool-id", "", "Cognito User Pool ID (optional - interactive selection if not provided)")
	cmd.Flags().StringVar(&filePath, "file", "", "Output file path (required)")

	cmd.MarkFlagRequired("file")

	return cmd
}

func runExport(userPoolID, filePath string) error {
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

	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	if err := client.ExportUsers(ctx, userPoolID, file); err != nil {
		return fmt.Errorf("failed to export users: %w", err)
	}

	fmt.Fprintf(os.Stderr, "\n%s\n", ui.FormatSuccess(fmt.Sprintf("Users exported to %s", filePath)))
	return nil
}
