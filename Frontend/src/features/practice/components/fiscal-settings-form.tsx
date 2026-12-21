"use client";

import { useId, useState } from "react";

import {
  AR_ISSUER_CONDITIONS,
  EMPTY_FISCAL_DRAFT,
  type FiscalDraft,
  type PracticeFiscal,
} from "@/features/practice/model";
import { apiErrorMessage, browserApi } from "@/shared/api/client";
import { useWritesLocked } from "@/shared/auth/practice";
import { Button } from "@/shared/ui/button";
import { ConfirmDialog } from "@/shared/ui/confirm-dialog";
import { Field, inputClass } from "@/shared/ui/field";

const MAX_PUNTO_VENTA = 99999;

/**
 * The fiscal identity the practice invoices with (S3).
 *
 * The four values are saved together or cleared together, which is why the only way to empty the
 * block is the button at the bottom: a form left blank and saved would take the practice back to
 * internal vouchers by accident.
 */
export function FiscalSettingsForm({
  initial,
  onSaved,
}: {
  initial: PracticeFiscal;
  onSaved: (saved: PracticeFiscal) => void;
}) {
  const [cuit, setCuit] = useState(initial.cuit);
  const [puntoVenta, setPuntoVenta] = useState(
    initial.puntoVenta === 0 ? "" : String(initial.puntoVenta),
  );
  const [condition, setCondition] = useState(initial.fiscalCondition);
  const [inicioActividades, setInicioActividades] = useState(initial.inicioActividades);
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [isConfirmingClear, setIsConfirmingClear] = useState(false);
  const writesLocked = useWritesLocked();

  const prefix = useId();
  const isConfigured = initial.configured;

  async function save(draft: FiscalDraft) {
    setError(null);
    setIsSubmitting(true);
    try {
      const result = await browserApi.PUT("/api/v1/practice/fiscal", { body: draft });
      if (result.error || !result.data) {
        setError(apiErrorMessage(result.error));
        return;
      }
      // The saved block is what the practice now has: the server trims, normalizes and can clear it,
      // so the fields take its answer. Without this, clearing the identity left the old values in the
      // inputs while the section already said the practice was back to internal vouchers only.
      setCuit(result.data.cuit);
      setPuntoVenta(result.data.puntoVenta === 0 ? "" : String(result.data.puntoVenta));
      setCondition(result.data.fiscalCondition);
      setInicioActividades(result.data.inicioActividades);
      onSaved(result.data);
    } catch {
      setError("No pudimos contactar al servidor. Revisá que la API esté corriendo.");
    } finally {
      setIsSubmitting(false);
    }
  }

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (writesLocked) return;

    const normalizedCUIT = cuit.replace(/[\s-]/g, "");
    const point = Number(puntoVenta);

    if (normalizedCUIT === "" || condition === "" || inicioActividades === "" || puntoVenta === "") {
      setError(
        isConfigured
          ? "Completá los cuatro datos fiscales."
          : "Completá los cuatro datos para poder emitir comprobantes electrónicos.",
      );
      return;
    }
    if (!Number.isInteger(point) || point < 1 || point > MAX_PUNTO_VENTA) {
      setError(`El punto de venta tiene que ser un número entre 1 y ${MAX_PUNTO_VENTA}.`);
      return;
    }

    await save({
      cuit: normalizedCUIT,
      puntoVenta: point,
      fiscalCondition: condition,
      inicioActividades,
    });
  }

  async function handleClear() {
    setIsConfirmingClear(false);
    await save(EMPTY_FISCAL_DRAFT);
  }

  return (
    <section
      aria-labelledby={`${prefix}-title`}
      className="rounded-[var(--radius-panel)] border border-border bg-surface p-5"
    >
      <header className="mb-4">
        <h2 id={`${prefix}-title`} className="text-base font-semibold text-ink">
          Datos fiscales del emisor
        </h2>
        <p className="mt-1 text-sm text-ink-muted">
          {isConfigured
            ? "Con estos datos el consultorio puede emitir comprobantes electrónicos."
            : "Sin estos datos el consultorio solo emite comprobantes internos."}
        </p>
      </header>

      <form onSubmit={handleSubmit} className="grid gap-4" noValidate>
        <Field
          htmlFor={`${prefix}-cuit`}
          label="CUIT del consultorio"
          hint="Once dígitos, sin guiones."
          error={undefined}
        >
          <input
            id={`${prefix}-cuit`}
            value={cuit}
            onChange={(event) => setCuit(event.target.value)}
            inputMode="numeric"
            autoComplete="off"
            maxLength={13}
            className={inputClass}
            disabled={writesLocked}
          />
        </Field>

        <Field
          htmlFor={`${prefix}-punto-venta`}
          label="Punto de venta"
          hint="El que ARCA asignó al consultorio."
          error={undefined}
        >
          <input
            id={`${prefix}-punto-venta`}
            value={puntoVenta}
            onChange={(event) => setPuntoVenta(event.target.value)}
            inputMode="numeric"
            autoComplete="off"
            maxLength={5}
            className={inputClass}
            disabled={writesLocked}
          />
        </Field>

        <Field
          htmlFor={`${prefix}-condition`}
          label="Condición frente al IVA"
          hint="La del consultorio, no la del paciente."
          error={undefined}
        >
          <select
            id={`${prefix}-condition`}
            value={condition}
            onChange={(event) => setCondition(event.target.value)}
            className={inputClass}
            disabled={writesLocked}
          >
            <option value="">Elegí una condición</option>
            {AR_ISSUER_CONDITIONS.map((option) => (
              <option key={option.code} value={option.code}>
                {option.label}
              </option>
            ))}
          </select>
        </Field>

        <Field
          htmlFor={`${prefix}-inicio`}
          label="Inicio de actividades"
          hint="La fecha que declaraste ante ARCA."
          error={undefined}
        >
          <input
            id={`${prefix}-inicio`}
            type="date"
            value={inicioActividades}
            onChange={(event) => setInicioActividades(event.target.value)}
            className={inputClass}
            disabled={writesLocked}
          />
        </Field>

        {error !== null && (
          <p role="alert" className="text-sm text-danger">
            {error}
          </p>
        )}

        <div className="flex flex-wrap items-center gap-3">
          <Button type="submit" variant="primary" busy={isSubmitting} disabled={writesLocked}>
            {isSubmitting ? "Guardando…" : "Guardar datos fiscales"}
          </Button>

          {isConfigured && (
            <Button
              variant="ghost"
              onClick={() => setIsConfirmingClear(true)}
              disabled={writesLocked || isSubmitting}
            >
              Borrar los datos fiscales
            </Button>
          )}
        </div>
      </form>

      <ConfirmDialog
        open={isConfirmingClear}
        title="¿Borrar los datos fiscales?"
        description="El consultorio vuelve a emitir solo comprobantes internos. Los comprobantes electrónicos ya emitidos no cambian."
        confirmLabel="Borrar los datos"
        busy={isSubmitting}
        onConfirm={() => void handleClear()}
        onCancel={() => setIsConfirmingClear(false)}
      />
    </section>
  );
}
