package whatsapp

import "context"

type OutboundMessage struct {
	Phone   string
	Content string
}

type Provider interface {
	SendText(ctx context.Context, msg OutboundMessage) error
}

type MockProvider struct{}

func (MockProvider) SendText(ctx context.Context, msg OutboundMessage) error { return nil }
