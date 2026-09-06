import { localeToBcp47 } from "./locale-tag";

function assert(condition: boolean, message: string): void {
  if (!condition) throw new Error(message);
}

assert(localeToBcp47("en") === "en-US", "en → en-US");
assert(localeToBcp47("fa") === "fa-IR", "fa → fa-IR");

console.log("locale-tag.selfcheck: ok");
