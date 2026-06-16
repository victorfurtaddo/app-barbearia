package calendar

import "context"

type Event struct {
	ID        string
	Summary   string
	StartsAt  string
	EndsAt    string
	CompanyID string
}

type Provider interface {
	CreateEvent(ctx context.Context, event Event) (string, error)
	CancelEvent(ctx context.Context, externalID string) error
}

type NoopProvider struct{}

func (NoopProvider) CreateEvent(ctx context.Context, event Event) (string, error) { return "", nil }
func (NoopProvider) CancelEvent(ctx context.Context, externalID string) error     { return nil }
