# Fluxo WhatsApp

Endpoint:

```http
POST /v1/webhooks/whatsapp/:provider
```

Payload generico:

```json
{
  "instance": "barbearia-demo",
  "phone": "5511999999999",
  "name": "Joao Cliente",
  "message": "Quero cortar cabelo amanha de manha com o Pedro",
  "message_type": "text",
  "provider_message_id": "abc123"
}
```

Teste local:

```bash
curl -X POST http://localhost:8080/v1/webhooks/whatsapp/waha \
  -H "Content-Type: application/json" \
  -d '{"instance":"barbearia-demo","phone":"5511999999999","name":"Joao Cliente","message":"Quero cortar cabelo amanha de manha com o Pedro","message_type":"text","provider_message_id":"abc123"}'
```

WAHA/Evolution e WhatsApp Cloud API ainda sao adapters futuros. Hoje a API persiste a conversa e retorna a resposta mockada.

## Normalizacao de payloads

O handler chama `whatsapp.NormalizeIncomingMessage(provider, body)` antes de tocar no fluxo de negocio. Assim, todos os providers viram o mesmo contrato interno:

```json
{
  "instance": "barbearia-demo",
  "phone": "5511999999999",
  "name": "Joao Cliente",
  "message": "Quero cortar cabelo amanha",
  "message_type": "text",
  "provider_message_id": "abc123",
  "from_me": false
}
```

Providers suportados no normalizador inicial:

- `waha`
- `evolution`, `evolution-api`, `evolutionapi`
- qualquer outro provider usando o payload generico original

Mensagens com `from_me=true` sao ignoradas para evitar loop do bot respondendo as proprias mensagens.

### Exemplo WAHA aceito

```json
{
  "event": "message",
  "session": "barbearia-demo",
  "payload": {
    "id": "wamid-1",
    "from": "5511999999999@c.us",
    "body": "Quero barba hoje a tarde",
    "type": "chat",
    "_data": {
      "notifyName": "Joao Cliente"
    }
  }
}
```

### Exemplo Evolution aceito

```json
{
  "event": "messages.upsert",
  "instance": "barbearia-demo",
  "data": {
    "key": {
      "remoteJid": "5511999999999@s.whatsapp.net",
      "id": "EVT1",
      "fromMe": false
    },
    "pushName": "Joao Cliente",
    "messageType": "conversation",
    "message": {
      "conversation": "Quero remarcar meu horario"
    }
  }
}
```
