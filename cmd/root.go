package cmd

import (
	"fmt"

	"github.com/osamaadam/awstb/internal/aws"
	"github.com/spf13/cobra"
)

var (
	awsProfile string
	awsRegion  string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "awstb",
	Short: "AWS Toolbox - Common AWS operations made easy",
	Long: `awstb is a TUI application that provides common AWS recipes
like restarting containers, managing Cognito users, and other AWS operations.`,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == "help" || cmd.Name() == "version" {
			return nil
		}

		if err := aws.VerifyCredentialsExist(); err != nil {
			return fmt.Errorf("AWS credentials not found: %w\n\nPlease configure your AWS credentials using one of these methods:\n"+
				"  1. Set environment variables: AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY\n"+
				"  2. Configure AWS credentials file: ~/.aws/credentials\n"+
				"  3. Use an IAM role when running on EC2, ECS, or Lambda", err)
		}

		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&awsProfile, "profile", "", "AWS profile to use from credentials file")
	rootCmd.PersistentFlags().StringVar(&awsRegion, "region", "", "AWS region to use (overrides AWS_REGION env var)")
}

// AddCommand adds a subcommand to the root command
func AddCommand(cmd *cobra.Command) {
	rootCmd.AddCommand(cmd)
}

// GetAWSProfile returns the configured AWS profile
func GetAWSProfile() string {
	return awsProfile
}

// GetAWSRegion returns the configured AWS region
func GetAWSRegion() string {
	return awsRegion
}
