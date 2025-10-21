package sqs

import (
	"github.com/spf13/cobra"
)

func NewSQSCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sqs",
		Short: "AWS SQS operations",
		Long:  "Manage AWS SQS queues",
	}

	cmd.AddCommand(purgeCmd())

	return cmd
}
