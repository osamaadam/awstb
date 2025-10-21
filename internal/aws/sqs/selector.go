package sqs

import (
	"context"
	"fmt"

	"github.com/osamaadam/awstb/internal/ui/selector"
)

func (c *Client) SelectQueues(ctx context.Context) ([]string, error) {
	queues, err := c.ListQueuesWithInfo(ctx)
	if err != nil {
		return nil, err
	}

	if len(queues) == 0 {
		return nil, fmt.Errorf("no queues found")
	}

	items := make([]selector.Item, len(queues))
	for i, queue := range queues {
		displayName := fmt.Sprintf("%s (%d messages)", queue.Name, queue.AvailableMessages)
		items[i] = selector.Item{ID: queue.Name, Name: displayName}
	}

	selected, err := selector.SelectMultiple("Select queues to purge:", items)
	if err != nil {
		return nil, err
	}

	return selected, nil
}
