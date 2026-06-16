package whatsapp

import (
	"encoding/json"
	"fmt"
	"strings"
)

type IncomingMessage struct {
	ProviderMessageID string         `json:"provider_message_id"`
	Instance          string         `json:"instance"`
	Phone             string         `json:"phone"`
	Name              string         `json:"name"`
	Message           string         `json:"message"`
	MessageType       string         `json:"message_type"`
	FromMe            bool           `json:"from_me"`
	Raw               map[string]any `json:"raw,omitempty"`
}

func NormalizeIncomingMessage(provider string, body []byte) (IncomingMessage, error) {
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return IncomingMessage{}, fmt.Errorf("invalid webhook json: %w", err)
	}

	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "waha":
		return normalizeWAHA(raw)
	case "evolution", "evolution-api", "evolutionapi":
		return normalizeEvolution(raw)
	default:
		return normalizeGeneric(raw)
	}
}

func normalizeGeneric(raw map[string]any) (IncomingMessage, error) {
	msg := IncomingMessage{
		Instance:          stringAt(raw, "instance"),
		Phone:             normalizePhone(stringAt(raw, "phone")),
		Name:              stringAt(raw, "name"),
		Message:           stringAt(raw, "message"),
		MessageType:       fallback(stringAt(raw, "message_type"), "text"),
		ProviderMessageID: stringAt(raw, "provider_message_id"),
		Raw:               raw,
	}
	return validateIncoming(msg)
}

func normalizeWAHA(raw map[string]any) (IncomingMessage, error) {
	payload := mapAt(raw, "payload")
	if len(payload) == 0 {
		payload = raw
	}

	msg := IncomingMessage{
		Instance:          firstNonEmpty(stringAt(raw, "session"), stringAt(raw, "instance"), stringAt(raw, "instance_name")),
		Phone:             normalizePhone(firstNonEmpty(stringAt(payload, "from"), stringAt(payload, "phone"), stringAt(payload, "chatId"))),
		Name:              firstNonEmpty(stringAt(payload, "pushName"), stringAt(payload, "notifyName"), stringAt(mapAt(payload, "_data"), "notifyName")),
		Message:           firstNonEmpty(stringAt(payload, "body"), stringAt(payload, "text"), stringAt(payload, "caption")),
		MessageType:       normalizeMessageType(firstNonEmpty(stringAt(payload, "type"), stringAt(payload, "messageType"))),
		ProviderMessageID: firstNonEmpty(stringAt(payload, "id"), stringAt(payload, "messageId"), stringAt(mapAt(payload, "id"), "_serialized")),
		FromMe:            boolAt(payload, "fromMe"),
		Raw:               raw,
	}

	if msg.Message == "" {
		msg.Message = extractNestedText(payload)
	}
	return validateIncoming(msg)
}

func normalizeEvolution(raw map[string]any) (IncomingMessage, error) {
	data := mapAt(raw, "data")
	if len(data) == 0 {
		data = raw
	}
	key := mapAt(data, "key")
	message := mapAt(data, "message")

	msg := IncomingMessage{
		Instance:          firstNonEmpty(stringAt(raw, "instance"), stringAt(raw, "instanceName"), stringAt(mapAt(raw, "instanceData"), "instanceName")),
		Phone:             normalizePhone(firstNonEmpty(stringAt(key, "remoteJid"), stringAt(data, "remoteJid"), stringAt(data, "from"), stringAt(raw, "phone"))),
		Name:              firstNonEmpty(stringAt(data, "pushName"), stringAt(data, "senderName"), stringAt(raw, "name")),
		Message:           firstNonEmpty(stringAt(message, "conversation"), stringAt(data, "messageText"), stringAt(data, "text"), stringAt(raw, "message")),
		MessageType:       normalizeMessageType(firstNonEmpty(stringAt(data, "messageType"), stringAt(raw, "messageType"), stringAt(raw, "message_type"))),
		ProviderMessageID: firstNonEmpty(stringAt(key, "id"), stringAt(data, "id"), stringAt(raw, "id")),
		FromMe:            boolAt(key, "fromMe"),
		Raw:               raw,
	}

	if msg.Message == "" {
		msg.Message = extractNestedText(message)
	}
	return validateIncoming(msg)
}

func validateIncoming(msg IncomingMessage) (IncomingMessage, error) {
	if msg.MessageType == "" {
		msg.MessageType = "text"
	}
	switch {
	case msg.Instance == "":
		return IncomingMessage{}, fmt.Errorf("webhook missing instance")
	case msg.Phone == "":
		return IncomingMessage{}, fmt.Errorf("webhook missing phone")
	case msg.Message == "":
		return IncomingMessage{}, fmt.Errorf("webhook missing message")
	default:
		return msg, nil
	}
}

func extractNestedText(raw map[string]any) string {
	for _, path := range [][]string{
		{"text", "body"},
		{"extendedTextMessage", "text"},
		{"imageMessage", "caption"},
		{"videoMessage", "caption"},
		{"documentMessage", "caption"},
		{"conversation"},
	} {
		if value := stringPath(raw, path...); value != "" {
			return value
		}
	}
	return ""
}

func normalizeMessageType(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "", "chat", "conversation", "extendedtextmessage":
		return "text"
	case "ptt", "audio", "audiomessage":
		return "audio"
	case "image", "imagemessage":
		return "image"
	case "video", "videomessage":
		return "video"
	default:
		return value
	}
}

func normalizePhone(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimSuffix(value, "@c.us")
	value = strings.TrimSuffix(value, "@s.whatsapp.net")
	value = strings.TrimSuffix(value, "@g.us")
	value = strings.Split(value, ":")[0]
	var out strings.Builder
	for _, char := range value {
		if char >= '0' && char <= '9' {
			out.WriteRune(char)
		}
	}
	return out.String()
}

func mapAt(raw map[string]any, key string) map[string]any {
	value, ok := raw[key].(map[string]any)
	if !ok {
		return map[string]any{}
	}
	return value
}

func stringAt(raw map[string]any, key string) string {
	value, ok := raw[key]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case json.Number:
		return typed.String()
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

func boolAt(raw map[string]any, key string) bool {
	value, ok := raw[key]
	if !ok {
		return false
	}
	typed, ok := value.(bool)
	return ok && typed
}

func stringPath(raw map[string]any, path ...string) string {
	cursor := raw
	for index, key := range path {
		if index == len(path)-1 {
			return stringAt(cursor, key)
		}
		cursor = mapAt(cursor, key)
		if len(cursor) == 0 {
			return ""
		}
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func fallback(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}
