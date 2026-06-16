package ai

import "context"

type OpenAIInterpreter struct{}

func NewOpenAIInterpreter() *OpenAIInterpreter { return &OpenAIInterpreter{} }

func (i *OpenAIInterpreter) InterpretAppointmentMessage(ctx context.Context, input AppointmentInterpretationInput) (*AppointmentInterpretationResult, error) {
	// TODO: call OpenAI Responses API with structured outputs/function calling.
	return NewRuleBasedInterpreter().InterpretAppointmentMessage(ctx, input)
}
