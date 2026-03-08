package cognito

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/osamaadam/awstb/cmd"
	"github.com/osamaadam/awstb/internal/aws"
	awscognito "github.com/osamaadam/awstb/internal/aws/cognito"
	"github.com/osamaadam/awstb/internal/ui"
	"github.com/spf13/cobra"
)

func importCmd() *cobra.Command {
	var userPoolID string
	var filePath string
	var emails string
	var emailFile string
	var dryRun bool
	var allowRecreate bool
	var continueOnError bool

	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import users into a Cognito User Pool from JSON Lines format",
		Long: `Import users into a Cognito User Pool from a file in JSON Lines (JSONL) format.
Each line should contain a complete user record including username, attributes, groups, and status.

Users are created with their attributes, groups are assigned, and user status is preserved.

If --pool-id is not provided, an interactive selector will display available user pools.`,
		Example: `  awstb cognito import --pool-id us-east-1_ABC123 --file users.jsonl
	awstb cognito import --file backup.jsonl
	awstb cognito import --file backup.jsonl --emails user1@example.com,user2@example.com --allow-recreate
	awstb cognito import --file backup.jsonl --email-file emails.txt --dry-run`,
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			targetEmails, err := collectTargetEmails(emails, emailFile)
			if err != nil {
				return err
			}

			if (strings.TrimSpace(emails) != "" || strings.TrimSpace(emailFile) != "") && len(targetEmails) == 0 {
				return fmt.Errorf("no valid emails were provided")
			}

			if len(targetEmails) > 0 && !allowRecreate && !dryRun {
				return fmt.Errorf("targeted import requires --allow-recreate unless using --dry-run")
			}

			if len(targetEmails) == 0 && allowRecreate {
				return fmt.Errorf("--allow-recreate can only be used with --emails or --email-file")
			}

			if len(targetEmails) == 0 && continueOnError {
				return fmt.Errorf("--continue-on-error can only be used with --emails or --email-file")
			}

			return runImport(userPoolID, filePath, targetEmails, dryRun, allowRecreate, continueOnError)
		},
	}

	cmd.Flags().StringVar(&userPoolID, "pool-id", "", "Cognito User Pool ID (optional - interactive selection if not provided)")
	cmd.Flags().StringVar(&filePath, "file", "", "Input file path (required)")
	cmd.Flags().StringVar(&emails, "emails", "", "Comma-separated emails to import")
	cmd.Flags().StringVar(&emailFile, "email-file", "", "Path to file containing one email per line")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show planned targeted import actions without mutating Cognito")
	cmd.Flags().BoolVar(&allowRecreate, "allow-recreate", false, "Allow deleting and recreating existing matched users during targeted import")
	cmd.Flags().BoolVar(&continueOnError, "continue-on-error", false, "Continue targeted import after per-user errors")

	cmd.MarkFlagRequired("file")

	return cmd
}

func runImport(userPoolID, filePath string, targetEmails map[string]struct{}, dryRun, allowRecreate, continueOnError bool) error {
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

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	if len(targetEmails) > 0 {
		if err := client.ImportUsersByEmail(ctx, userPoolID, file, targetEmails, dryRun, allowRecreate, continueOnError); err != nil {
			return fmt.Errorf("failed to import users by email: %w", err)
		}
		fmt.Fprintf(os.Stderr, "\n%s\n", ui.FormatSuccess("Targeted user import completed"))
		return nil
	}

	if err := client.ImportUsers(ctx, userPoolID, file); err != nil {
		return fmt.Errorf("failed to import users: %w", err)
	}

	fmt.Fprintf(os.Stderr, "\n%s\n", ui.FormatSuccess("Users imported successfully"))
	return nil
}

func collectTargetEmails(emails, emailFile string) (map[string]struct{}, error) {
	result := make(map[string]struct{})

	if strings.TrimSpace(emails) != "" {
		for _, email := range strings.Split(emails, ",") {
			normalized := normalizeEmail(email)
			if normalized == "" {
				continue
			}
			result[normalized] = struct{}{}
		}
	}

	if strings.TrimSpace(emailFile) != "" {
		file, err := os.Open(emailFile)
		if err != nil {
			return nil, fmt.Errorf("failed to open email file: %w", err)
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			normalized := normalizeEmail(scanner.Text())
			if normalized == "" {
				continue
			}
			result[normalized] = struct{}{}
		}

		if err := scanner.Err(); err != nil {
			return nil, fmt.Errorf("failed reading email file: %w", err)
		}
	}

	return result, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
