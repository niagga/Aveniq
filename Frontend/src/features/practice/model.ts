import type { components } from "@/shared/api/schema";

/** Issuer's fiscal identity of the practice, as the API publishes it (GET/PUT /practice/fiscal). */
export type PracticeFiscal = components["schemas"]["FiscalBody"];

/** What the settings screen sends: the whole block, or four empty values to clear it. */
export type FiscalDraft = components["schemas"]["FiscalDraftBody"];

/**
 * The conditions a practice can invoice with.
 *
 * `consumidor_final` is missing on purpose: it is a condition of the receiver, not of the issuer,
 * and a practice that picked it could not issue a voucher at all. The backend accepts any code the
 * Argentine catalog knows; these are the ones an issuer can be.
 */
export const AR_ISSUER_CONDITIONS = [
  { code: "monotributo", label: "Monotributo" },
  { code: "responsable_inscripto", label: "Responsable inscripto" },
  { code: "exento", label: "Exento" },
] as const;

/** The empty block: sending it takes the practice back to internal vouchers only. */
export const EMPTY_FISCAL_DRAFT: FiscalDraft = {
  cuit: "",
  puntoVenta: 0,
  fiscalCondition: "",
  inicioActividades: "",
};

/** A practice invoices electronically only when the whole block is configured. */
export function isFiscalConfigured(fiscal: PracticeFiscal | null): boolean {
  return fiscal?.configured === true;
}
