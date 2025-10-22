package ecs

import (
	"context"
	"fmt"
	"strings"

	"github.com/osamaadam/awstb/cmd"
	"github.com/osamaadam/awstb/internal/aws"
	awsecs "github.com/osamaadam/awstb/internal/aws/ecs"
	"github.com/osamaadam/awstb/internal/ui/selector"
	"github.com/spf13/cobra"
)

func restartCmd() *cobra.Command {
	var cluster string
	var services string

	cmd := &cobra.Command{
		Use:   "restart",
		Short: "Restart one or more ECS services (force new deployment)",
		Example: `  awstb ecs restart --cluster main-cluster --service "service-1,service-2"
  awstb ecs restart # interactive selection`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRestart(cluster, services)
		},
	}

	cmd.Flags().StringVar(&cluster, "cluster", "", "ECS cluster name (optional; interactive if not provided)")
	cmd.Flags().StringVar(&services, "service", "", "Comma-separated list of ECS service names (optional; interactive if not provided)")

	return cmd
}

func runRestart(cluster, services string) error {
	ctx := context.Background()
	profile := cmd.GetAWSProfile()
	region := cmd.GetAWSRegion()

	awsClient, err := aws.NewClient(ctx, profile, region)
	if err != nil {
		return fmt.Errorf("failed to create AWS client: %w", err)
	}
	ecsClient := &awsecs.Client{Client: awsClient}

	if cluster == "" {
		clusters, err := ecsClient.ListClusters(ctx)
		if err != nil {
			return fmt.Errorf("failed to list ECS clusters: %w", err)
		}
		if len(clusters) == 0 {
			return fmt.Errorf("no ECS clusters found")
		}
		items := make([]selector.Item, len(clusters))
		for i, c := range clusters {
			items[i] = selector.Item{ID: c, Name: c}
		}
		cluster, err = selector.Select("Select ECS cluster", items)
		if err != nil {
			return err
		}
	}

	var serviceList []string
	if services == "" {
		serviceList, err = ecsClient.ListServices(ctx, cluster)
		if err != nil {
			return fmt.Errorf("failed to list ECS services: %w", err)
		}
		if len(serviceList) == 0 {
			return fmt.Errorf("no services found in cluster %s", cluster)
		}
		items := make([]selector.Item, len(serviceList))
		for i, s := range serviceList {
			items[i] = selector.Item{ID: s, Name: s}
		}
		serviceList, err = selector.SelectMultiple("Select ECS services to restart", items)
		if err != nil {
			return err
		}
	} else {
		serviceList = strings.Split(services, ",")
		for i := range serviceList {
			serviceList[i] = strings.TrimSpace(serviceList[i])
		}
	}

	for _, svc := range serviceList {
		err := ecsClient.RestartService(ctx, cluster, svc)
		if err != nil {
			fmt.Printf("Failed to restart service %s: %v\n", svc, err)
		} else {
			fmt.Printf("Restarted service %s in cluster %s\n", svc, cluster)
		}
	}
	return nil
}
