package ecs

import (
	"context"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/ecs"
	"github.com/osamaadam/awstb/internal/awsutil"
)

// RestartService forces a new deployment of an ECS service.
func (c *Client) RestartService(ctx context.Context, cluster, service string) error {
	ecsClient := ecs.NewFromConfig(c.Client.Cfg)
	_, err := ecsClient.UpdateService(ctx, &ecs.UpdateServiceInput{
		Cluster:            &cluster,
		Service:            &service,
		ForceNewDeployment: true,
	})
	return err
}

// ListClusters returns a list of ECS cluster names.
func (c *Client) ListClusters(ctx context.Context) ([]string, error) {
	ecsClient := ecs.NewFromConfig(c.Client.Cfg)
	var names []string
	err := awsutil.Paginate(ctx, func(token *string) (*string, error) {
		out, err := ecsClient.ListClusters(ctx, &ecs.ListClustersInput{
			NextToken: token,
		})
		if err != nil {
			return nil, err
		}
		for _, arn := range out.ClusterArns {
			parts := strings.Split(arn, "/")
			if len(parts) > 1 {
				names = append(names, parts[len(parts)-1])
			}
		}
		return out.NextToken, nil
	})
	if err != nil {
		return nil, err
	}
	return names, nil
}

// ListServices returns a list of ECS service names in a cluster.
func (c *Client) ListServices(ctx context.Context, cluster string) ([]string, error) {
	ecsClient := ecs.NewFromConfig(c.Client.Cfg)
	var names []string
	err := awsutil.Paginate(ctx, func(token *string) (*string, error) {
		out, err := ecsClient.ListServices(ctx, &ecs.ListServicesInput{
			Cluster:   &cluster,
			NextToken: token,
		})
		if err != nil {
			return nil, err
		}
		for _, arn := range out.ServiceArns {
			parts := strings.Split(arn, "/")
			if len(parts) > 1 {
				names = append(names, parts[len(parts)-1])
			}
		}
		return out.NextToken, nil
	})
	if err != nil {
		return nil, err
	}
	return names, nil
}
