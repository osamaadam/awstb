package aws

import (
	"fmt"
	"os"
)

// VerifyCredentialsExist checks if AWS credentials are configured via environment
// variables or the standard AWS credentials file. Returns an error if no credentials
// are found.
func VerifyCredentialsExist() error {
	if os.Getenv("AWS_ACCESS_KEY_ID") != "" && os.Getenv("AWS_SECRET_ACCESS_KEY") != "" {
		return nil
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("unable to determine home directory: %w", err)
	}

	credentialsPath := fmt.Sprintf("%s/.aws/credentials", homeDir)
	if _, err := os.Stat(credentialsPath); err == nil {
		return nil
	}

	if os.Getenv("AWS_WEB_IDENTITY_TOKEN_FILE") != "" && os.Getenv("AWS_ROLE_ARN") != "" {
		return nil
	}

	return fmt.Errorf("no AWS credentials found")
}
