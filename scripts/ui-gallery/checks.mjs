// In-page check functions. Playwright serializes these with fn.toString(), so each
// function must be self-contained: no references to module-level names.

// Overflow, small targets (when withTargets) and unnamed interactive elements.
// Returns { overflow: { document, elements }, smallTargets | null, unnamed }.
export function collectDomChecks(withTargets) {
  const INTERACTIVE =
    'a[href], button, input:not([type=hidden]), select, textarea, [role=button], [role=link], [role=tab], [role=checkbox], [role=switch], [role=menuitem], [tabindex]:not([tabindex="-1"])';
  const MIN_PX = 44;
  const MAX_DESCRIBE = 80;
  const MAX_OVERFLOW_ELEMENTS = 5;
  const CLIPPING = /^(hidden|clip|auto|scroll)$/;
  const viewportWidth = window.innerWidth;

  // Ids and hashes change per record: UUIDs and runs of 8+ hex or digits become "#".
  const stableText = (text) =>
    text
      .replace(
        /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/gi,
        "#",
      )
      .replace(/[0-9a-f]{8,}/gi, "#");

  const describe = (el) => {
    const id = el.id ? `#${el.id}` : "";
    const classes = [...el.classList]
      .slice(0, 2)
      .map((name) => `.${name}`)
      .join("");
    const head = `${el.tagName.toLowerCase()}${id}${classes}`;
    const text = (el.textContent || "")
      .slice(0, 200)
      .replace(/\s+/g, " ")
      .trim();
    const full = stableText(text ? `${head} "${text}"` : head);
    return full.length > MAX_DESCRIBE
      ? `${full.slice(0, MAX_DESCRIBE - 1)}…`
      : full;
  };

  const isShown = (el) => {
    if (getComputedStyle(el).visibility === "hidden") return false;
    const rect = el.getBoundingClientRect();
    return rect.width > 0 && rect.height > 0;
  };

  const textOf = (node) =>
    node ? (node.textContent || "").replace(/\s+/g, " ").trim() : "";

  const accessibleName = (el) => {
    const ariaLabel = (el.getAttribute("aria-label") || "").trim();
    if (ariaLabel) return ariaLabel;
    const labelledBy = (el.getAttribute("aria-labelledby") || "")
      .split(/\s+/)
      .filter(Boolean)
      .map((id) => textOf(document.getElementById(id)))
      .join(" ")
      .trim();
    if (labelledBy) return labelledBy;
    const title = (el.getAttribute("title") || "").trim();
    if (title) return title;
    if (el.id) {
      const label = document.querySelector(`label[for="${CSS.escape(el.id)}"]`);
      if (textOf(label)) return textOf(label);
    }
    const wrapping = el.closest("label");
    if (textOf(wrapping)) return textOf(wrapping);
    const text = textOf(el);
    if (text) return text;
    const img = el.querySelector("img[alt]");
    if (img?.alt.trim()) return img.alt.trim();
    const isInput = el.tagName === "INPUT";
    if (
      isInput &&
      ["submit", "button", "reset"].includes(el.type) &&
      el.value.trim()
    ) {
      return el.value.trim();
    }
    const placeholder = (el.placeholder || "").trim();
    if ((isInput || el.tagName === "TEXTAREA") && placeholder)
      return placeholder;
    return "";
  };

  // Past the edge, but clipped by an ancestor that is itself inside the viewport.
  const insideViewport = (rect) =>
    rect.left >= -1 && rect.right <= viewportWidth + 1;
  const clippedByAncestor = (el) => {
    for (
      let node = el.parentElement;
      node && node !== document.documentElement;
      node = node.parentElement
    ) {
      if (
        CLIPPING.test(getComputedStyle(node).overflowX) &&
        insideViewport(node.getBoundingClientRect())
      ) {
        return true;
      }
    }
    return false;
  };

  // A target inside a label at least 44 px square is reachable through the label.
  const insideLargeLabel = (el) => {
    const labels = [el.closest("label")];
    if (el.id) {
      labels.push(document.querySelector(`label[for="${CSS.escape(el.id)}"]`));
    }
    return labels.some((label) => {
      if (!label) return false;
      const rect = label.getBoundingClientRect();
      return rect.width >= MIN_PX && rect.height >= MIN_PX;
    });
  };

  const docOverflow = document.documentElement.scrollWidth > viewportWidth + 1;
  const overflowing = [];
  for (const el of document.querySelectorAll("body *")) {
    if (overflowing.length >= MAX_OVERFLOW_ELEMENTS) break;
    const rect = el.getBoundingClientRect();
    const past = rect.right > viewportWidth + 1 || rect.left < -1;
    if (past && !clippedByAncestor(el)) overflowing.push(describe(el));
  }

  const smallTargets = [];
  const unnamed = [];
  for (const el of document.querySelectorAll(INTERACTIVE)) {
    if (!isShown(el)) continue;
    if (!accessibleName(el)) unnamed.push(describe(el));
    if (withTargets) {
      if (el.tagName === "A" && el.closest("p")) continue;
      if (el.closest('[aria-hidden="true"], [inert]')) continue;
      if (insideLargeLabel(el)) continue;
      const rect = el.getBoundingClientRect();
      if (rect.width < MIN_PX || rect.height < MIN_PX) {
        smallTargets.push({
          el: describe(el),
          w: Math.round(rect.width),
          h: Math.round(rect.height),
        });
      }
    }
  }

  return {
    overflow: { document: docOverflow, elements: overflowing },
    smallTargets: withTargets ? smallTargets : null,
    unnamed,
  };
}

// Runs axe-core (injected beforehand) and keeps serious and critical violations.
export async function runAxeInPage() {
  const result = await window.axe.run(document, {
    resultTypes: ["violations"],
  });
  return result.violations
    .filter((v) => v.impact === "serious" || v.impact === "critical")
    .map((v) => ({
      id: v.id,
      impact: v.impact,
      help: v.help,
      targets: v.nodes.slice(0, 3).map((node) => String(node.target.join(" "))),
    }));
}
