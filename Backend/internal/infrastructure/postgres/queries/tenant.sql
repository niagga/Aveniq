-- name: CreateTenant :one
INSERT INTO tenants (id, slug, name, status, trial_ends_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $6)
RETURNING *;

-- name: GetTenantBySlug :one
SELECT *
FROM tenants
WHERE slug = $1;

-- name: GetTenantByID :one
-- The identity-scoped read: a session may only fetch the practice its token names.
SELECT *
FROM tenants
WHERE id = $1;

-- name: GetTenantFiscal :one
-- The issuer's fiscal identity, read on its own: it changes on its own schedule and nothing in the
-- tenant lifecycle depends on it.
SELECT cuit, punto_venta, fiscal_condition, inicio_actividades
FROM tenants
WHERE id = $1;

-- name: UpdateTenantFiscal :execrows
-- Writes the four columns as one block, including the all-NULL form that means "does not invoice
-- electronically". The check constraint refuses a half-written block before it reaches a reader.
UPDATE tenants
SET cuit = $2,
    punto_venta = $3,
    fiscal_condition = $4,
    inicio_actividades = $5,
    updated_at = $6
WHERE id = $1;
