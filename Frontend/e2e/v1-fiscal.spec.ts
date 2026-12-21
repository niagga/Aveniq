import { expect, test } from "@playwright/test";

import { signIn } from "./helpers";

/**
 * v1 T1 (S3): the practice saves the fiscal identity it invoices with, and can take it back to
 * internal vouchers only.
 *
 * The test leaves the practice unconfigured on purpose: it is the state every other spec expects
 * from the seed, and the demo practice is shared.
 */

const FISCAL = {
  cuit: "20111111112",
  puntoVenta: "3",
  inicioActividades: "2024-03-01",
};

test("the owner saves the fiscal identity and then clears it", async ({ page }) => {
  await signIn(page);

  await page.goto("/mi-consultorio");
  await expect(page.getByRole("heading", { name: "Datos fiscales del emisor" })).toBeVisible();

  // The seed leaves the practice without a fiscal identity, and that is a state, not an error.
  await expect(
    page.getByText("Sin estos datos el consultorio solo emite comprobantes internos."),
  ).toBeVisible();

  await page.getByLabel("CUIT del consultorio").fill(FISCAL.cuit);
  await page.getByLabel("Punto de venta").fill(FISCAL.puntoVenta);
  await page.getByLabel("Condición frente al IVA").selectOption("monotributo");
  await page.getByLabel("Inicio de actividades").fill(FISCAL.inicioActividades);
  await page.getByRole("button", { name: "Guardar datos fiscales" }).click();

  await expect(
    page.getByText("Con estos datos el consultorio puede emitir comprobantes electrónicos."),
  ).toBeVisible({ timeout: 15_000 });
  await expect(page.getByLabel("CUIT del consultorio")).toHaveValue(FISCAL.cuit);

  // Saving the same four values is what a reload should read back.
  await page.reload();
  await expect(page.getByLabel("CUIT del consultorio")).toHaveValue(FISCAL.cuit);
  await expect(page.getByLabel("Punto de venta")).toHaveValue(FISCAL.puntoVenta);
  await expect(page.getByLabel("Condición frente al IVA")).toHaveValue("monotributo");
  await expect(page.getByLabel("Inicio de actividades")).toHaveValue(FISCAL.inicioActividades);

  await page.getByRole("button", { name: "Borrar los datos fiscales" }).click();
  await page.getByRole("button", { name: "Borrar los datos", exact: true }).click();

  await expect(
    page.getByText("Sin estos datos el consultorio solo emite comprobantes internos."),
  ).toBeVisible({ timeout: 15_000 });
  await expect(page.getByLabel("CUIT del consultorio")).toHaveValue("");
  await expect(page.getByRole("button", { name: "Borrar los datos fiscales" })).toHaveCount(0);
});
