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

func importCmd() *cobra.Command {
	var userPoolID string
	var filePath string

	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import users into a Cognito User Pool from JSON Lines format",
		Long: `Import users into a Cognito User Pool from a file in JSON Lines (JSONL) format.
Each line should contain a complete user record including username, attributes, groups, and status.

Users are created with their attributes, groups are assigned, and user status is preserved.

If --pool-id is not provided, an interactive selector will display available user pools.`,
		Example: `  awstb cognito import --pool-id us-east-1_ABC123 --file users.jsonl
  awstb cognito import --file backup.jsonl`,
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			return runImport(userPoolID, filePath)
		},
	}

	cmd.Flags().StringVar(&userPoolID, "pool-id", "", "Cognito User Pool ID (optional - interactive selection if not provided)")
	cmd.Flags().StringVar(&filePath, "file", "", "Input file path (required)")

	cmd.MarkFlagRequired("file")

	return cmd
}

func runImport(userPoolID, filePath string) error {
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

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	if err := client.ImportUsers(ctx, userPoolID, file); err != nil {
		return fmt.Errorf("failed to import users: %w", err)
	}

	fmt.Fprintf(os.Stderr, "\n%s\n", ui.FormatSuccess("Users imported successfully"))
	return nil
}
