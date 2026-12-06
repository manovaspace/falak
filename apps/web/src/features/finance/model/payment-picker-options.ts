/** The label of a party payment detail in a picker: its value, then its holder name when there is one. */
export function paymentDetailLabel(detail: {
  value: string;
  holder_name?: string | null;
}): string {
  return `${detail.value}${detail.holder_name ? ` · ${detail.holder_name}` : ""}`;
}

/** True when the picker search text is found in the option's searchable text, ignoring case and outer spaces. */
export function matchesPickerQuery(haystack: string, query: string): boolean {
  return haystack.toLowerCase().includes(query.trim().toLowerCase());
}
