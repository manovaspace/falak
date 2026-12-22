import { useEffect } from "react";
import { useActiveSite } from "../../../lib/active-site";
import { useCan } from "../../../shared/capabilities";
import type { TransactionWizardFields } from "./use-transaction-wizard-fields";

/**
 * Syncs `siteId` in `TransactionWizard` with the shell active site when visible
 * and writable, while clearing `siteId` whenever the category hides `site`.
 */
export function useWizardActiveSiteDefault({
  siteVisibility,
  draftLoading,
  fields,
}: {
  siteVisibility: "required" | "optional" | "hidden";
  draftLoading: boolean;
  fields: TransactionWizardFields;
}) {
  const can = useCan();
  const { activeSiteId } = useActiveSite();
  const canWriteActiveSite =
    activeSiteId !== "" &&
    (can("finance.entries.write", { siteId: activeSiteId }) ||
      can("finance.entries.write.own", { siteId: activeSiteId }));

  useEffect(() => {
    if (siteVisibility === "hidden") {
      if (fields.form.getValues("siteId") !== "") {
        fields.form.setValue("siteId", "");
      }
      return;
    }
    if (
      !draftLoading &&
      !fields.siteManualRef.current &&
      canWriteActiveSite &&
      fields.form.getValues("siteId") === ""
    ) {
      fields.form.setValue("siteId", activeSiteId);
    }
  }, [
    siteVisibility,
    activeSiteId,
    canWriteActiveSite,
    draftLoading,
    fields.form,
    fields.siteManualRef,
  ]);
}
