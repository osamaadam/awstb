package sqs

import (
	"context"
	"fmt"
	"sort"
	"time"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/osamaadam/awstb/internal/ui/spinner"
)

type QueueInfo struct {
	URL               string
	Name              string
	AvailableMessages int32
}

func (c *Client) ListQueues(ctx context.Context) ([]string, error) {
	sqsClient := sqs.NewFromConfig(c.Cfg)

	input := &sqs.ListQueuesInput{}
	result, err := sqsClient.ListQueues(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to list queues: %w", err)
	}

	return result.QueueUrls, nil
}

func (c *Client) ListQueuesWithInfo(ctx context.Context) ([]QueueInfo, error) {
	sqsClient := sqs.NewFromConfig(c.Cfg)

	input := &sqs.ListQueuesInput{}
	result, err := sqsClient.ListQueues(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to list queues: %w", err)
	}

	fetchSpinner := spinner.NewSpinner("Fetching queue info")
	fetchSpinner.Start()
	defer fetchSpinner.Done()

	type queueResult struct {
		info QueueInfo
		err  error
	}

	resultsChan := make(chan queueResult, len(result.QueueUrls))

	for _, url := range result.QueueUrls {
		go func(queueURL string) {
			const maxRetries = 3
			var lastErr error

			for attempt := 0; attempt < maxRetries; attempt++ {
				if attempt > 0 {
					time.Sleep(time.Duration(1<<uint(attempt)) * time.Second)
				}

				attrInput := &sqs.GetQueueAttributesInput{
					QueueUrl: awssdk.String(queueURL),
					AttributeNames: []types.QueueAttributeName{
						types.QueueAttributeNameApproximateNumberOfMessages,
					},
				}

				attrResult, err := sqsClient.GetQueueAttributes(ctx, attrInput)
				if err != nil {
					lastErr = err
					continue
				}

				var msgCount int32
				if countStr, ok := attrResult.Attributes["ApproximateNumberOfMessages"]; ok {
					fmt.Sscanf(countStr, "%d", &msgCount)
				}

				name := extractQueueName(queueURL)
				resultsChan <- queueResult{
					info: QueueInfo{
						URL:               queueURL,
						Name:              name,
						AvailableMessages: msgCount,
					},
				}
				return
			}

			resultsChan <- queueResult{err: lastErr}
		}(url)
	}

	queues := make([]QueueInfo, 0, len(result.QueueUrls))
	for i := 0; i < len(result.QueueUrls); i++ {
		res := <-resultsChan
		if res.err == nil {
			queues = append(queues, res.info)
		}
		fetchSpinner.UpdateCount(i + 1)
	}

	sort.Slice(queues, func(i, j int) bool {
		return queues[i].AvailableMessages > queues[j].AvailableMessages
	})

	return queues, nil
}

func extractQueueName(url string) string {
	if len(url) == 0 {
		return ""
	}
	lastSlash := -1
	for i := len(url) - 1; i >= 0; i-- {
		if url[i] == '/' {
			lastSlash = i
			break
		}
	}
	if lastSlash == -1 {
		return url
	}
	return url[lastSlash+1:]
}

func (c *Client) PurgeQueue(ctx context.Context, queueName string) error {
	sqsClient := sqs.NewFromConfig(c.Cfg)

	queues, err := c.ListQueues(ctx)
	if err != nil {
		return err
	}

	var queueURL string
	for _, url := range queues {
		if containsQueueName(url, queueName) {
			queueURL = url
			break
		}
	}

	if queueURL == "" {
		return fmt.Errorf("queue not found: %s", queueName)
	}

	input := &sqs.PurgeQueueInput{
		QueueUrl: awssdk.String(queueURL),
	}

	_, err = sqsClient.PurgeQueue(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to purge queue: %w", err)
	}

	return nil
}

func containsQueueName(url, name string) bool {
	return len(url) >= len(name) && url[len(url)-len(name):] == name
}
