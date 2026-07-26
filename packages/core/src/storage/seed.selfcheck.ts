/**
 * Runnable assert demo for story/QA seed playlists.
 * Fail-fast if applyMovement throws or alert bands are too thin.
 */
import assert from "node:assert/strict";

import { computeStockAlerts, summarizeAlerts } from "../domain/alerts";
import { MOVEMENT_TYPES, WASTE_REASON_CODES } from "../domain/enums";
import {
  buildSeedState,
  QA_MOVEMENT_TEMPLATES,
  STORY_MOVEMENT_TEMPLATES,
} from "./seed/index";

const FIXED_NOW = Date.parse("2026-07-26T12:00:00.000Z");

function assertPlaylistPrefix(): void {
  assert.ok(
    QA_MOVEMENT_TEMPLATES.length > STORY_MOVEMENT_TEMPLATES.length,
    "QA playlist must be longer than story",
  );
  for (let i = 0; i < STORY_MOVEMENT_TEMPLATES.length; i += 1) {
    assert.equal(
      QA_MOVEMENT_TEMPLATES[i]?.id,
      STORY_MOVEMENT_TEMPLATES[i]?.id,
      `QA must share story id at index ${i}`,
    );
  }
}

function assertStoryCoverage(): void {
  const story = buildSeedState("story", FIXED_NOW);
  assert.equal(story.meta.seedProfile, "story");
  assert.equal(story.movements.length, STORY_MOVEMENT_TEMPLATES.length);
  assert.ok(story.movements.length >= 12, "story should have a usable ledger");

  const types = new Set(story.movements.map((m) => m.type));
  for (const t of MOVEMENT_TYPES) {
    assert.ok(types.has(t), `story missing movement type ${t}`);
  }

  const alerts = computeStockAlerts(story);
  const summary = summarizeAlerts(alerts);
  assert.ok(summary.critical >= 1, "story needs ≥1 critical alert");
  assert.ok(summary.approaching >= 1, "story needs ≥1 approaching alert");

  const scopes = new Set(alerts.map((a) => a.scope));
  assert.ok(scopes.has("house"), "story needs a house alert");
  assert.ok(scopes.has("location"), "story needs a location alert");

  const chicken = story.items.find((i) => i.id === "item-chicken-breast");
  assert.equal(
    chicken?.unitCostToman,
    320_000,
    "receive should bump chicken cost",
  );
}

function assertQaCoverage(): void {
  const qa = buildSeedState("qa", FIXED_NOW);
  assert.equal(qa.meta.seedProfile, "qa");
  assert.equal(qa.movements.length, QA_MOVEMENT_TEMPLATES.length);

  const reasons = new Set(
    qa.movements.filter((m) => m.type === "waste").map((m) => m.reasonCode),
  );
  for (const code of WASTE_REASON_CODES) {
    assert.ok(reasons.has(code), `QA missing waste reason ${code}`);
  }

  const nestedStock = qa.movements.some(
    (m) =>
      m.type === "transfer" &&
      (m.toLocationId === "loc-cooler-shelf-b" ||
        m.fromLocationId === "loc-cooler-shelf-b"),
  );
  assert.ok(nestedStock, "QA should move stock through nested cooler shelf");

  const alerts = computeStockAlerts(qa);
  const summary = summarizeAlerts(alerts);
  assert.ok(summary.critical >= 1, "QA needs ≥1 critical alert");
  assert.ok(summary.approaching >= 1, "QA needs ≥1 approaching alert");

  const inactiveMoved = qa.movements.some(
    (m) =>
      m.itemId === "item-old-mustard" ||
      m.fromLocationId === "loc-old-freezer" ||
      m.toLocationId === "loc-old-freezer",
  );
  assert.equal(inactiveMoved, false, "no movements against inactive entities");

  const actors = new Set(qa.movements.map((m) => m.actorRole));
  assert.ok(actors.has("staff") && actors.has("manager"), "mixed actors");
}

assertPlaylistPrefix();
assertStoryCoverage();
assertQaCoverage();

console.log("seed.selfcheck: ok");
