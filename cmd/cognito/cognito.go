package cognito

import (
	"github.com/spf13/cobra"
)

// NewCognitoCmd creates and returns the cognito command group
func NewCognitoCmd() *cobra.Command {
	cognitoCmd := &cobra.Command{
		Use:   "cognito",
		Short: "Manage AWS Cognito operations",
		Long:  `Perform various AWS Cognito operations like setting passwords, managing users, and more.`,
	}

	cognitoCmd.AddCommand(newSetPasswordCmd())

	return cognitoCmd
}
