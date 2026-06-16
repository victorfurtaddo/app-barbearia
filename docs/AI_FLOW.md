# Fluxo de IA

Interface principal:

```go
type Interpreter interface {
    InterpretAppointmentMessage(ctx context.Context, input AppointmentInterpretationInput) (*AppointmentInterpretationResult, error)
}
```

Intents suportadas:

- `ask_missing_information`
- `check_availability`
- `create_appointment`
- `cancel_appointment`
- `reschedule_appointment`
- `handoff_to_human`
- `unknown`

O MVP usa `RuleBasedInterpreter`, que identifica palavras como `cancelar`, `remarcar`, `amanha`, `manha`, `corte` e `barba`.

Proximo passo: implementar `OpenAIInterpreter` com structured outputs e function calling para chamar ferramentas como `check_availability`, `create_appointment` e `reschedule_appointment`.

