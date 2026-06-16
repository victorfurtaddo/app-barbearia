# Banco de Dados

As migrations goose ficam em `apps/api/db/migrations`.

Rodar migrations:

```bash
cd apps/api
goose -dir db/migrations postgres "$DATABASE_URL" up
```

O schema e multi-tenant por `company_id` e, nos fluxos operacionais, por `branch_id`.

Tabelas principais:

- `companies`, `branches`
- `professionals`, `services`, `professional_services`
- `customers`, `appointments`
- `working_hours`, `schedule_blocks`
- `whatsapp_connections`, `conversation_sessions`, `messages`, `ai_tool_calls`
- `jobs`

O seed `00002_seed_demo.sql` cria `Barbearia Demo`, unidade, profissional Pedro, servico Corte de cabelo, horarios e a conexao `barbearia-demo`.

