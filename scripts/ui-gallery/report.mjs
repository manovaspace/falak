// Writes metrics.json, index.html, and the .ui-gallery/latest link.
import { lstat, symlink, unlink, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { CHECK_NAMES, failuresOf } from "./failures.mjs";
import { slugOf } from "./routes.mjs";

export function runStamp(date) {
  const pad = (n) => String(n).padStart(2, "0");
  return [
    date.getFullYear(),
    pad(date.getMonth() + 1),
    pad(date.getDate()),
    "-",
    pad(date.getHours()),
    pad(date.getMinutes()),
    pad(date.getSeconds()),
  ].join("");
}

export async function writeRunFiles(runDir, metrics) {
  await writeFile(
    join(runDir, "metrics.json"),
    `${JSON.stringify(metrics, null, 2)}\n`,
  );
  await writeFile(join(runDir, "index.html"), renderHtml(metrics));
}

// Points .ui-gallery/latest at the run. Never replaces a real directory.
export async function updateLatest(outRoot, stamp) {
  const link = join(outRoot, "latest");
  let stat = null;
  try {
    stat = await lstat(link);
  } catch (err) {
    if (err.code !== "ENOENT") throw err;
  }
  if (stat && !stat.isSymbolicLink()) return false;
  if (stat) await unlink(link);
  await symlink(stamp, link, "dir");
  return true;
}

export function escapeHtml(value) {
  return String(value)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

const STYLE = `
:root { color-scheme: light dark; --bg: #f7f7f5; --fg: #1d1d1b; --muted: #6b6b66; --line: #d9d9d4; --card: #ffffff; --bad: #b3261e; --ok: #2e7d32; }
@media (prefers-color-scheme: dark) { :root { --bg: #161615; --fg: #ecece6; --muted: #a3a39c; --line: #3a3a37; --card: #222220; --bad: #ff8a80; --ok: #81c784; } }
* { box-sizing: border-box; }
body { margin: 0; padding: 16px; font: 14px/1.5 system-ui, sans-serif; background: var(--bg); color: var(--fg); }
h1 { font-size: 20px; margin: 0 0 8px; }
h2 { font-size: 15px; margin: 0 0 8px; word-break: break-all; }
h3 { font-size: 13px; margin: 12px 0 4px; }
h4 { font-size: 13px; margin: 6px 0 2px; color: var(--muted); }
.meta { color: var(--muted); }
.totals { display: flex; flex-wrap: wrap; gap: 8px; margin: 12px 0; padding: 0; list-style: none; }
.chip { border: 1px solid var(--line); border-radius: 999px; padding: 2px 10px; background: var(--card); }
.new { color: var(--bad); font-weight: 600; }
.ok { color: var(--ok); }
.toc { display: flex; flex-wrap: wrap; gap: 6px 14px; padding: 0; list-style: none; }
.count { color: var(--muted); }
section { margin: 24px 0; padding-top: 12px; border-top: 1px solid var(--line); }
.row { display: flex; gap: 12px; overflow-x: auto; align-items: flex-start; padding-bottom: 8px; }
.shot { margin: 0; flex: 0 0 auto; }
.shot img { display: block; max-height: 70vh; width: auto; border: 1px solid var(--line); background: var(--card); }
.shot figcaption { color: var(--muted); font-size: 12px; margin-top: 4px; }
.missing { padding: 24px; color: var(--muted); border: 1px dashed var(--line); }
.fails ul { margin: 0; padding-inline-start: 20px; }
.fails code { word-break: break-all; font-size: 12px; }
.warnings li { font-size: 12px; }
`;

export function renderHtml(metrics) {
  const newSet = new Set(metrics.newFailures);
  const sections = metrics.routes.map((entry) =>
    renderRoute(entry, metrics.widths, newSet),
  );
  const toc = metrics.routes
    .map((entry) => {
      const count = routeFailures(entry).length;
      return `<li><a href="#r-${slugOf(entry.route)}">${escapeHtml(templateOf(entry))}</a> <span class="count">${count}</span></li>`;
    })
    .join("");
  const totals = CHECK_NAMES.map(
    (name) =>
      `<li class="chip">${name}: <strong>${metrics.totals.byCheck[name]}</strong></li>`,
  ).join("");
  const skipped = metrics.skipped
    .map((s) => `<li>${escapeHtml(s.route)}: ${escapeHtml(s.reason)}</li>`)
    .join("");
  const warnings = metrics.warnings
    .map((w) => `<li>${escapeHtml(w)}</li>`)
    .join("");
  return `<!doctype html>
<html lang="en" dir="ltr">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>UI gallery ${escapeHtml(metrics.base)}</title>
<style>${STYLE}</style>
</head>
<body>
<header>
<h1>UI gallery</h1>
<p class="meta">Base <strong>${escapeHtml(metrics.base)}</strong> · ${escapeHtml(metrics.startedAt)} · widths ${metrics.widths.join(", ")} · session ${escapeHtml(sessionText(metrics.session))}</p>
<ul class="totals">${totals}<li class="chip ${metrics.totals.newFailures ? "new" : "ok"}">new failures: <strong>${metrics.totals.newFailures}</strong></li></ul>
<ul class="toc">${toc}</ul>
</header>
<main>
${sections.join("\n")}
<section>
<h2>Warnings and skipped routes</h2>
<ul class="warnings">${warnings || "<li>none</li>"}</ul>
<h4>Skipped</h4>
<ul class="warnings">${skipped || "<li>none</li>"}</ul>
</section>
</main>
</body>
</html>
`;
}

// Older metrics have no template field; the resolved route stands in.
function templateOf(entry) {
  return entry.template ?? entry.route;
}

function renderRoute(entry, widths, newSet) {
  const finalUrls = [...new Set(entry.captures.map((c) => c.finalUrl))];
  const shots = entry.captures.map(renderShot).join("");
  return `<section id="r-${slugOf(entry.route)}">
<h2>${escapeHtml(templateOf(entry))}</h2>
<p class="count">resolved ${escapeHtml(entry.route)} · final ${escapeHtml(finalUrls.join(" , "))}</p>
<div class="row">${shots}</div>
<div class="fails">${renderFailures(entry, widths, newSet)}</div>
</section>`;
}

function renderShot(capture) {
  const caption = `${capture.width}px${capture.redirect ? ` · redirected to ${escapeHtml(capture.redirect.to)}` : ""}`;
  if (!capture.shot) {
    return `<figure class="shot"><div class="missing">no screenshot</div><figcaption>${caption}</figcaption></figure>`;
  }
  const src = escapeHtml(capture.shot);
  return `<figure class="shot"><a href="${src}" target="_blank" rel="noopener"><img src="${src}" loading="lazy" alt="${caption}"></a><figcaption>${caption}</figcaption></figure>`;
}

function routeFailures(entry) {
  return entry.captures.flatMap((capture) =>
    failuresOf(templateOf(entry), capture),
  );
}

function renderFailures(entry, widths, newSet) {
  const failures = routeFailures(entry);
  if (failures.length === 0) return `<p class="ok">no mechanical failures</p>`;
  return widths
    .map((width) => {
      const here = failures.filter((f) => f.width === width);
      if (here.length === 0) return "";
      const byCheck = CHECK_NAMES.map((check) => {
        const items = here.filter((f) => f.check === check);
        if (items.length === 0) return "";
        const lines = items
          .map((f) => {
            const tag = newSet.has(f.key)
              ? '<span class="new">NEW</span> '
              : "";
            const times =
              f.count > 1 ? ` <span class="count">×${f.count}</span>` : "";
            return `<li>${tag}<code>${escapeHtml(f.detail)}</code>${times}</li>`;
          })
          .join("");
        return `<h4>${check} (${items.length})</h4><ul>${lines}</ul>`;
      }).join("");
      return `<h3>${width}px</h3>${byCheck}`;
    })
    .join("");
}

export function sessionText(session) {
  if (!session || session.mode === "not needed") return "not needed";
  const where = session.file ? ` (${session.file})` : "";
  if (session.mode === "reused")
    return `reused saved session, ${session.ageMinutes} min old${where}`;
  return `signed in once${session.reason ? `, ${session.reason}` : ""}${where}`;
}
