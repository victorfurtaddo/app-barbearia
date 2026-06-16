# Arquitetura

O projeto usa monorepo simples com `apps/api` e `apps/web`.

O backend Go concentra os dominios em uma unica aplicacao modular. A API HTTP usa Echo, a persistencia usa PostgreSQL e a estrutura ja separa repositorio, servico de disponibilidade, interpretador de IA e adapters externos.

Fluxo principal:

1. Cliente envia mensagem pelo WhatsApp.
2. Provider WAHA/Evolution chama `POST /v1/webhooks/whatsapp/:provider`.
3. API resolve empresa/unidade pela instancia.
4. API salva cliente, sessao, mensagem e chamada IA.
5. Interpretador retorna intent estruturada.
6. API salva resposta do bot e retorna o texto que seria enviado.

Adapters preparados:

- WhatsApp: `internal/domain/whatsapp`.
- IA OpenAI: `internal/domain/ai/openai.go`.
- Google Calendar: `internal/domain/calendar`.
- Jobs: `internal/domain/jobs`.

