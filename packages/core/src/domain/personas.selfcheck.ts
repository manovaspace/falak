import assert from "node:assert/strict";

import { DEMO_PERSONAS, findStaffAvatar } from "./personas";

for (const persona of DEMO_PERSONAS) {
  assert.equal(
    /\(|\)/.test(persona.name),
    false,
    `persona ${persona.id} should keep role out of the display name`,
  );
}

assert.equal(
  findStaffAvatar("reza")?.title,
  "سرآشپز",
  "chef title should stay available as separate metadata",
);

assert.equal(
  findStaffAvatar("alireza")?.avatar_url,
  "/avatars/alireza.svg",
  "manager avatar asset should stay available for card-based auth UI",
);

console.log("personas.selfcheck: ok");
