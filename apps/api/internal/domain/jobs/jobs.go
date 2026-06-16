package jobs

import "context"

type Queue interface {
	Enqueue(ctx context.Context, jobType string, payload map[string]any) error
}

type InlineQueue struct{}

func (InlineQueue) Enqueue(ctx context.Context, jobType string, payload map[string]any) error {
	return nil
}
