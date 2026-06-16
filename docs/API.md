# API

Base local: `http://localhost:8080/v1`

Endpoints iniciais:

- `POST /companies`, `GET /companies`, `GET /companies/:id`
- `POST /branches`, `GET /branches?company_id=...`
- `POST /professionals`, `GET /professionals?company_id=...&branch_id=...`
- `PATCH /professionals/:id/active`
- `POST /services`, `GET /services?company_id=...&branch_id=...`
- `PATCH /services/:id/active`
- `POST /professional-services`
- `GET /customers?company_id=...`
- `POST /appointments`
- `GET /appointments?company_id=...&branch_id=...&date=YYYY-MM-DD`
- `POST /appointments/:id/cancel`
- `POST /appointments/:id/reschedule`
- `GET /availability?company_id=...&branch_id=...&professional_id=...&service_id=...&date=YYYY-MM-DD`
- `POST /webhooks/whatsapp/:provider`

Exemplo de disponibilidade:

```bash
curl "http://localhost:8080/v1/availability?company_id=11111111-1111-1111-1111-111111111111&branch_id=22222222-2222-2222-2222-222222222222&professional_id=33333333-3333-3333-3333-333333333333&service_id=44444444-4444-4444-4444-444444444444&date=2026-06-16"
```

