-- name: ListCompanies :many
SELECT id, name, slug, document, created_at, updated_at FROM companies ORDER BY created_at DESC;

-- name: GetCompany :one
SELECT id, name, slug, document, created_at, updated_at FROM companies WHERE id = $1;

