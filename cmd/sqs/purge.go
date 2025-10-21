package sqs

import (
	"context"
	"fmt"
	"strings"

	"github.com/osamaadam/awstb/internal/aws"
	"github.com/osamaadam/awstb/internal/aws/sqs"
	"github.com/osamaadam/awstb/internal/ui"
	"github.com/spf13/cobra"
)

func purgeCmd() *cobra.Command {
	var queueNames string

	cmd := &cobra.Command{
		Use:   "purge",
		Short: "Purge SQS queues",
		Long:  "Purge one or more SQS queues. If --queue is not provided, shows an interactive selector.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runPurge(cmd, queueNames)
		},
	}

	cmd.Flags().StringVar(&queueNames, "queue", "", "Comma-separated list of queue names to purge")

	return cmd
}

func runPurge(cmd *cobra.Command, queueNames string) error {
	ctx := context.Background()
	profile, _ := cmd.Flags().GetString("profile")
	region, _ := cmd.Flags().GetString("region")

	awsClient, err := aws.NewClient(ctx, profile, region)
	if err != nil {
		return err
	}

	client := &sqs.Client{Client: awsClient}

	var queues []string
	if queueNames != "" {
		queues = strings.Split(queueNames, ",")
		for i := range queues {
			queues[i] = strings.TrimSpace(queues[i])
		}
	} else {
		selected, err := client.SelectQueues(ctx)
		if err != nil {
			return err
		}
		queues = selected
	}

	if len(queues) == 0 {
		return fmt.Errorf("no queues selected")
	}

	for _, queue := range queues {
		if err := client.PurgeQueue(ctx, queue); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "%s\n", ui.FormatError(fmt.Errorf("failed to purge queue %s: %w", queue, err)))
			continue
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "%s\n", ui.FormatSuccess(fmt.Sprintf("Purged queue: %s", queue)))
	}

	return nil
}
