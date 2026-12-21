-- Aveniq — the issuer's fiscal identity (v1/T1, S3).
--
-- ARCA does not invoice on behalf of a name: it needs a CUIT, a point of sale, the condition in
-- front of the VAT and the start of the activities. Those are the practice's, not the patient's
-- and not the client's, so they live on tenants — the isolation root, and the only table that was
-- still missing them.
--
-- The block is all or nothing. A practice that has not decided to invoice electronically keeps
-- four NULLs; a practice that has decided cannot be half configured, because half an issuer is a
-- voucher that cannot be issued after the patient has already left. The condition is referenced
-- against the catalog of the practice's own country, the same way clients is (0026), so the
-- column can never hold a condition the organism does not know.
--
-- No row-level security here, like the rest of tenants: this table is the isolation root (0001)
-- and every read of it is keyed by an identity taken from a signed token.

-- +goose Up
ALTER TABLE tenants
    ADD COLUMN cuit               text,
    ADD COLUMN punto_venta        integer,
    ADD COLUMN fiscal_condition   text,
    ADD COLUMN inicio_actividades date;

ALTER TABLE tenants
    ADD CONSTRAINT tenants_cuit_shape CHECK (cuit IS NULL OR cuit ~ '^[0-9]{11}$'),
    ADD CONSTRAINT tenants_punto_venta_range CHECK (
        punto_venta IS NULL OR (punto_venta BETWEEN 1 AND 99999)
    ),
    ADD CONSTRAINT tenants_fiscal_condition_fk
        FOREIGN KEY (country, fiscal_condition) REFERENCES fiscal_conditions (country_code, code),
    ADD CONSTRAINT tenants_fiscal_complete CHECK (
        (
            cuit IS NULL AND punto_venta IS NULL
            AND fiscal_condition IS NULL AND inicio_actividades IS NULL
        )
        OR (
            cuit IS NOT NULL AND punto_venta IS NOT NULL
            AND fiscal_condition IS NOT NULL AND inicio_actividades IS NOT NULL
        )
    );

COMMENT ON COLUMN tenants.cuit IS 'CUIT of the issuer, eleven digits without separators. NULL until the practice invoices electronically.';
COMMENT ON COLUMN tenants.punto_venta IS 'ARCA point of sale the electronic vouchers are issued against.';
COMMENT ON COLUMN tenants.fiscal_condition IS 'Condition in front of the VAT, from the catalog of the practice country.';
COMMENT ON COLUMN tenants.inicio_actividades IS 'Start of activities declared to the fiscal authority.';

-- +goose Down
ALTER TABLE tenants DROP CONSTRAINT IF EXISTS tenants_fiscal_complete;
ALTER TABLE tenants DROP CONSTRAINT IF EXISTS tenants_fiscal_condition_fk;
ALTER TABLE tenants DROP CONSTRAINT IF EXISTS tenants_punto_venta_range;
ALTER TABLE tenants DROP CONSTRAINT IF EXISTS tenants_cuit_shape;

ALTER TABLE tenants
    DROP COLUMN IF EXISTS inicio_actividades,
    DROP COLUMN IF EXISTS fiscal_condition,
    DROP COLUMN IF EXISTS punto_venta,
    DROP COLUMN IF EXISTS cuit;
