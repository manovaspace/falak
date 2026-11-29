import { readFile } from "node:fs/promises";
import { createServer } from "node:http";
import { extname, join, resolve, sep } from "node:path";
import { GalleryError } from "./errors.mjs";
import { makeFilter } from "./routes.mjs";

const MIME_TYPES = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".mjs": "text/javascript; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".json": "application/json; charset=utf-8",
  ".svg": "image/svg+xml",
  ".woff": "font/woff",
  ".woff2": "font/woff2",
  ".png": "image/png",
  ".jpg": "image/jpeg",
};

export async function readStorybookStories(
  staticDir,
  { prefix = "pages-", filter = null } = {},
) {
  let raw;
  try {
    raw = await readFile(join(staticDir, "index.json"), "utf8");
  } catch (err) {
    if (err.code === "ENOENT") {
      throw new GalleryError(
        `no static Storybook at ${staticDir}; run bun run build-storybook first`,
      );
    }
    throw err;
  }
  const index = JSON.parse(raw);
  const matches = makeFilter(filter);
  const entries = Object.values(index.entries ?? index.stories ?? {});
  return entries
    .filter(
      (entry) =>
        entry.type === "story" &&
        entry.id.startsWith(prefix) &&
        matches(entry.id),
    )
    .sort((a, b) => a.id.localeCompare(b.id))
    .map((entry) => ({
      id: entry.id,
      title: entry.title,
      name: entry.name,
      route: `/iframe.html?id=${encodeURIComponent(entry.id)}&viewMode=story&globals=locale:fa`,
      template: `/storybook/${entry.id}`,
    }));
}

export function serveStorybookStatic(staticDir) {
  const root = resolve(staticDir);
  const server = createServer(async (req, res) => {
    const pathname = decodeURIComponent(
      new URL(req.url ?? "/", "http://127.0.0.1").pathname,
    );
    const rel = pathname.endsWith("/") ? `${pathname}index.html` : pathname;
    const file = resolve(root, `.${rel.startsWith("/") ? rel : `/${rel}`}`);
    if (file !== root && !file.startsWith(root + sep)) {
      res.writeHead(403).end();
      return;
    }
    try {
      const body = await readFile(file);
      res.writeHead(200, {
        "content-type": MIME_TYPES[extname(file)] ?? "application/octet-stream",
      });
      res.end(body);
    } catch {
      res.writeHead(404).end();
    }
  });
  return new Promise((resolveServer, reject) => {
    server.on("error", reject);
    server.listen(0, "127.0.0.1", () => {
      const address = server.address();
      resolveServer({
        origin: `http://127.0.0.1:${address.port}`,
        close: () => new Promise((done) => server.close(() => done())),
      });
    });
  });
}
