const NESTED_INTERACTIVE_SELECTOR = [
  "button",
  "a[href]",
  "input",
  "select",
  "textarea",
  "[role='button']",
  "[role='link']",
  "[role='menuitem']",
  "[contenteditable='true']",
].join(",");

export type RowKeyEvent = {
  key: string;
  target?: unknown;
  currentTarget?: unknown;
};

/**
 * Decides whether a keyboard event on a clickable table row should activate it.
 *
 * Enter and Space activate a row, but the event is ignored when it comes from a
 * nested interactive element (for example the quick-payment button inside a
 * receipt row). The caller is responsible for calling `preventDefault()`, so
 * that Space does not scroll the page.
 */
export function rowKeyActivates(event: RowKeyEvent): boolean {
  if (event.key !== "Enter" && event.key !== " ") return false;
  return !originatesFromNestedInteractive(event);
}

function originatesFromNestedInteractive(event: RowKeyEvent): boolean {
  const { target, currentTarget } = event;
  if (!target || !currentTarget || target === currentTarget) return false;

  const element = target as { closest?: (selector: string) => unknown };
  if (typeof element.closest !== "function") return false;

  const match = element.closest(NESTED_INTERACTIVE_SELECTOR);
  return Boolean(match && match !== currentTarget);
}
