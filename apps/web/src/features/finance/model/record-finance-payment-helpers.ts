import type { EntityPickerOption } from "../../../components/wizards/EntityPicker";

export type RecordFinancePaymentInitial = {
  counterpartyId?: string;
  direction?: "in" | "out";
  amount?: string;
};

/** Merges parties and providers into deduplicated picker options. */
export function buildCounterpartyOptions(
  parties: readonly { id: string; displayName: string }[],
  providers: readonly { id: string; name: string; phone?: string | null }[],
  localizeDigits: (value: string) => string,
): EntityPickerOption[] {
  const rows: EntityPickerOption[] = [];
  const seen = new Set<string>();
  for (const party of parties) {
    seen.add(party.id);
    rows.push({ id: party.id, label: party.displayName, icon: "users" });
  }
  for (const provider of providers) {
    if (seen.has(provider.id)) continue;
    rows.push({
      id: provider.id,
      label: provider.name,
      description: provider.phone ? localizeDigits(provider.phone) : undefined,
      icon: "users",
    });
  }
  return rows;
}
