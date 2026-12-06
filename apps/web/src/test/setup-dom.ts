// Preload for `bun test` (bunfig.toml: [test] preload). Bun runs every test file
// in one process, so the DOM is registered once here instead of per file; a
// per-file registration would leak into later files in an order-dependent way.
import { GlobalRegistrator } from "@happy-dom/global-registrator";

// GlobalRegistrator replaces every window property that differs from Node's
// global, including fetch, URL, timers and the encoders. The app and the other
// workspaces use those through Node semantics, so keep the Node versions and
// register only the DOM surface (document, elements, events, storage, layout).
const NODE_OWNED_GLOBALS = [
  "fetch",
  "Request",
  "Response",
  "Headers",
  "FormData",
  "URL",
  "URLSearchParams",
  "AbortController",
  "AbortSignal",
  "Blob",
  "File",
  "crypto",
  "TextEncoder",
  "TextDecoder",
  "structuredClone",
  "queueMicrotask",
  "setTimeout",
  "clearTimeout",
  "setInterval",
  "clearInterval",
  "setImmediate",
  "clearImmediate",
  "MessageChannel",
  "MessagePort",
  "MessageEvent",
  "BroadcastChannel",
  "WebSocket",
  "performance",
  "ReadableStream",
  "WritableStream",
  "TransformStream",
] as const;

const nodeOwned = new Map<string, PropertyDescriptor>();
for (const key of NODE_OWNED_GLOBALS) {
  const descriptor = Object.getOwnPropertyDescriptor(globalThis, key);
  if (descriptor) nodeOwned.set(key, descriptor);
}

GlobalRegistrator.register({ url: "http://localhost/" });

for (const [key, descriptor] of nodeOwned) {
  Object.defineProperty(globalThis, key, descriptor);
}

// Happy DOM exposes the storages as getter-only accessors. Tests swap in fake
// storage by assignment, which throws on a getter, so make them plain writable
// properties that hold the same objects.
for (const key of ["localStorage", "sessionStorage"] as const) {
  Object.defineProperty(globalThis, key, {
    value: globalThis[key],
    writable: true,
    configurable: true,
    enumerable: true,
  });
}
