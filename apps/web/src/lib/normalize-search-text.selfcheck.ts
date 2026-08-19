import assert from "node:assert/strict";

import {
  includesNormalizedText,
  normalizeSearchText,
} from "./normalize-search-text";

assert.equal(
  includesNormalizedText("تخم‌مرغ تازه", "تخم مرغ"),
  true,
  "regular-space queries should match half-space item names",
);

assert.equal(
  includesNormalizedText("تخم مرغ تازه", "تخم‌مرغ"),
  true,
  "half-space queries should match regular-space item names",
);

assert.equal(
  normalizeSearchText("  تخم‌مرغ   تازه  "),
  "تخم مرغ تازه",
  "normalizer should collapse half-space and repeated whitespace",
);

console.log("normalize-search-text selfcheck ok");
