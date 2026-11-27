"use client";

import { useCallback, useEffect, useState } from "react";

import type { PracticeFiscal } from "@/features/practice/model";
import { browserApi } from "@/shared/api/client";

/**
 * The issuer's fiscal identity of the caller's practice.
 *
 * A practice that does not invoice electronically yet answers an empty block with
 * `configured = false`, which is a state and not an error: the screen shows the form empty instead
 * of hiding it behind a failure.
 */
export function usePracticeFiscal(enabled: boolean) {
  const [fiscal, setFiscal] = useState<PracticeFiscal | null>(null);
  const [failedStatus, setFailedStatus] = useState<number | null>(null);

  const reload = useCallback(async () => {
    const { data, response } = await browserApi.GET("/api/v1/practice/fiscal");
    if (!response.ok) {
      setFailedStatus(response.status);
      return;
    }
    setFailedStatus(null);
    if (data) setFiscal(data);
  }, []);

  useEffect(() => {
    if (!enabled) return;
    let active = true;
    void (async () => {
      if (active) await reload();
    })();
    return () => {
      active = false;
    };
  }, [enabled, reload]);

  return { fiscal, failedStatus, reload, setFiscal };
}
