package ai

import (
	"context"
	"strings"
)

type Intent string

const (
	IntentAskMissingInformation Intent = "ask_missing_information"
	IntentCheckAvailability     Intent = "check_availability"
	IntentCreateAppointment     Intent = "create_appointment"
	IntentCancelAppointment     Intent = "cancel_appointment"
	IntentRescheduleAppointment Intent = "reschedule_appointment"
	IntentHandoffToHuman        Intent = "handoff_to_human"
	IntentUnknown               Intent = "unknown"
)

type AppointmentInterpretationInput struct {
	CompanyID string
	BranchID  string
	Phone     string
	Name      string
	Message   string
	Context   map[string]any
}

type AppointmentInterpretationResult struct {
	Intent           Intent         `json:"intent"`
	ServiceName      string         `json:"service_name,omitempty"`
	ProfessionalName string         `json:"professional_name,omitempty"`
	DateHint         string         `json:"date_hint,omitempty"`
	TimeHint         string         `json:"time_hint,omitempty"`
	MissingFields    []string       `json:"missing_fields,omitempty"`
	Reply            string         `json:"reply"`
	Raw              map[string]any `json:"raw,omitempty"`
}

type Interpreter interface {
	InterpretAppointmentMessage(ctx context.Context, input AppointmentInterpretationInput) (*AppointmentInterpretationResult, error)
}

type RuleBasedInterpreter struct{}

func NewRuleBasedInterpreter() *RuleBasedInterpreter { return &RuleBasedInterpreter{} }

func (i *RuleBasedInterpreter) InterpretAppointmentMessage(ctx context.Context, input AppointmentInterpretationInput) (*AppointmentInterpretationResult, error) {
	msg := strings.ToLower(input.Message)
	result := &AppointmentInterpretationResult{Intent: IntentAskMissingInformation}

	switch {
	case containsAny(msg, "cancelar", "desmarcar"):
		result.Intent = IntentCancelAppointment
		result.Reply = "Posso te ajudar a cancelar. Me informe o dia e horario do agendamento, por favor."
	case containsAny(msg, "remarcar", "mudar horario", "trocar horario"):
		result.Intent = IntentRescheduleAppointment
		result.Reply = "Claro. Qual novo dia e horario voce prefere?"
	case containsAny(msg, "disponivel", "horario", "agenda", "manha", "tarde", "amanha", "hoje"):
		result.Intent = IntentCheckAvailability
		result.ServiceName = guessService(msg)
		result.ProfessionalName = guessProfessional(msg)
		result.DateHint = guessDate(msg)
		result.TimeHint = guessTime(msg)
		result.Reply = "Vou verificar os horarios disponiveis para voce."
	case containsAny(msg, "confirmar", "fechar", "pode marcar", "quero marcar", "agendar"):
		result.Intent = IntentCreateAppointment
		result.ServiceName = guessService(msg)
		result.ProfessionalName = guessProfessional(msg)
		result.DateHint = guessDate(msg)
		result.TimeHint = guessTime(msg)
		result.Reply = "Perfeito, vou tentar criar seu agendamento com os dados informados."
	default:
		result.Intent = IntentAskMissingInformation
		result.MissingFields = []string{"servico", "dia", "horario"}
		result.Reply = "Para agendar, me diga qual servico deseja, o dia e um horario ou periodo de preferencia."
	}
	return result, nil
}

func containsAny(value string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(value, term) {
			return true
		}
	}
	return false
}

func guessService(msg string) string {
	if strings.Contains(msg, "barba") {
		return "Barba"
	}
	if strings.Contains(msg, "cabelo") || strings.Contains(msg, "corte") {
		return "Corte de cabelo"
	}
	return ""
}

func guessProfessional(msg string) string {
	for _, name := range []string{"pedro", "joao", "joao", "ana", "maria"} {
		if strings.Contains(msg, name) {
			return strings.Title(name)
		}
	}
	return ""
}

func guessDate(msg string) string {
	if strings.Contains(msg, "amanha") {
		return "tomorrow"
	}
	if strings.Contains(msg, "hoje") {
		return "today"
	}
	return ""
}

func guessTime(msg string) string {
	if strings.Contains(msg, "manha") {
		return "morning"
	}
	if strings.Contains(msg, "tarde") {
		return "afternoon"
	}
	if strings.Contains(msg, "noite") {
		return "evening"
	}
	return ""
}
