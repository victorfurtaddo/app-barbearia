package whatsapp

import "testing"

func TestNormalizeGenericWebhook(t *testing.T) {
	msg, err := NormalizeIncomingMessage("custom", []byte(`{
		"instance":"barbearia-demo",
		"phone":"5511999999999",
		"name":"Joao Cliente",
		"message":"Quero cortar cabelo amanha",
		"message_type":"text",
		"provider_message_id":"abc123"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if msg.Instance != "barbearia-demo" || msg.Phone != "5511999999999" || msg.MessageType != "text" {
		t.Fatalf("unexpected normalized message: %#v", msg)
	}
}

func TestNormalizeWAHAWebhook(t *testing.T) {
	msg, err := NormalizeIncomingMessage("waha", []byte(`{
		"event":"message",
		"session":"barbearia-demo",
		"payload":{
			"id":"wamid-1",
			"from":"5511999999999@c.us",
			"body":"Quero barba hoje a tarde",
			"type":"chat",
			"_data":{"notifyName":"Joao Cliente"}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if msg.Instance != "barbearia-demo" || msg.Phone != "5511999999999" || msg.Name != "Joao Cliente" || msg.Message != "Quero barba hoje a tarde" {
		t.Fatalf("unexpected normalized WAHA message: %#v", msg)
	}
}

func TestNormalizeEvolutionWebhook(t *testing.T) {
	msg, err := NormalizeIncomingMessage("evolution", []byte(`{
		"event":"messages.upsert",
		"instance":"barbearia-demo",
		"data":{
			"key":{"remoteJid":"5511999999999@s.whatsapp.net","id":"EVT1","fromMe":false},
			"pushName":"Joao Cliente",
			"messageType":"conversation",
			"message":{"conversation":"Quero remarcar meu horario"}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if msg.Instance != "barbearia-demo" || msg.Phone != "5511999999999" || msg.ProviderMessageID != "EVT1" || msg.MessageType != "text" {
		t.Fatalf("unexpected normalized Evolution message: %#v", msg)
	}
}
