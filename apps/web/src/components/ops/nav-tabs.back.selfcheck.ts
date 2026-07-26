import assert from "node:assert/strict";

import { resolveBackNav } from "./nav-tabs";

assert.equal(resolveBackNav("/catalog")?.href, "/settings");
assert.equal(resolveBackNav("/locations")?.href, "/settings");
assert.equal(resolveBackNav("/data")?.href, "/settings");
assert.equal(resolveBackNav("/alerts")?.href, "/settings");
assert.equal(resolveBackNav("/movements/receive")?.href, "/movements");
assert.equal(resolveBackNav("/movements/waste")?.titleKey, "movement.waste");
assert.equal(resolveBackNav("/settings"), null);
assert.equal(resolveBackNav("/movements"), null);
assert.equal(resolveBackNav("/"), null);

console.log("nav-tabs.back.selfcheck: ok");
