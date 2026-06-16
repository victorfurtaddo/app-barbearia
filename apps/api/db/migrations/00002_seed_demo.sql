-- +goose Up
INSERT INTO companies (id, name, slug, document)
VALUES ('11111111-1111-1111-1111-111111111111', 'Barbearia Demo', 'barbearia-demo', NULL)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO branches (id, company_id, name, phone, address, timezone)
VALUES ('22222222-2222-2222-2222-222222222222', '11111111-1111-1111-1111-111111111111', 'Unidade Centro', '5511999990000', 'Rua Exemplo, 100', 'America/Sao_Paulo')
ON CONFLICT DO NOTHING;

INSERT INTO professionals (id, company_id, branch_id, name, phone, email, active)
VALUES ('33333333-3333-3333-3333-333333333333', '11111111-1111-1111-1111-111111111111', '22222222-2222-2222-2222-222222222222', 'Pedro', '5511988880000', 'pedro@example.com', true)
ON CONFLICT DO NOTHING;

INSERT INTO services (id, company_id, branch_id, name, description, duration_minutes, price_cents, active)
VALUES ('44444444-4444-4444-4444-444444444444', '11111111-1111-1111-1111-111111111111', '22222222-2222-2222-2222-222222222222', 'Corte de cabelo', 'Corte masculino completo', 30, 5000, true)
ON CONFLICT DO NOTHING;

INSERT INTO professional_services (professional_id, service_id)
VALUES ('33333333-3333-3333-3333-333333333333', '44444444-4444-4444-4444-444444444444')
ON CONFLICT DO NOTHING;

INSERT INTO working_hours (company_id, branch_id, professional_id, weekday, starts_at, ends_at, active)
SELECT '11111111-1111-1111-1111-111111111111', '22222222-2222-2222-2222-222222222222', '33333333-3333-3333-3333-333333333333', weekday, '09:00', '18:00', true
FROM generate_series(1, 6) AS weekday;

INSERT INTO whatsapp_connections (company_id, branch_id, provider, instance_name, phone, status, metadata)
VALUES ('11111111-1111-1111-1111-111111111111', '22222222-2222-2222-2222-222222222222', 'waha', 'barbearia-demo', '5511999990000', 'connected', '{"mock": true}'::jsonb)
ON CONFLICT (provider, instance_name) DO NOTHING;

-- +goose Down
DELETE FROM whatsapp_connections WHERE instance_name = 'barbearia-demo';
DELETE FROM working_hours WHERE company_id = '11111111-1111-1111-1111-111111111111';
DELETE FROM professional_services WHERE professional_id = '33333333-3333-3333-3333-333333333333';
DELETE FROM services WHERE id = '44444444-4444-4444-4444-444444444444';
DELETE FROM professionals WHERE id = '33333333-3333-3333-3333-333333333333';
DELETE FROM branches WHERE id = '22222222-2222-2222-2222-222222222222';
DELETE FROM companies WHERE id = '11111111-1111-1111-1111-111111111111';

