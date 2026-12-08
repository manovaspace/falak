import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import {
  computeMinutes,
  isValidShifts,
  parseWholeTomanToMinorUnits,
  workLogErrorKey,
} from "./work-log-helpers";

describe("work-log-helpers", () => {
  it("computes integer minutes (1..1440) and validates shifts (1..10)", () => {
    assert.equal(computeMinutes("7", "30"), 450);
    assert.equal(computeMinutes("24", "0"), 1440);
    assert.equal(computeMinutes("0", "0"), null);
    assert.equal(computeMinutes("24", "1"), null);
    assert.equal(computeMinutes("1.5", "0"), null);

    assert.equal(isValidShifts(1), true);
    assert.equal(isValidShifts(10), true);
    assert.equal(isValidShifts(0), false);
    assert.equal(isValidShifts(11), false);
    assert.equal(isValidShifts(1.5), false);
  });

  it("parses whole Toman to minor units and refuses decimals", () => {
    assert.equal(parseWholeTomanToMinorUnits("350000"), "3500000");
    assert.equal(parseWholeTomanToMinorUnits("۳۵۰,۰۰۰"), "3500000");
    assert.equal(parseWholeTomanToMinorUnits("350000.5"), null);
    assert.equal(parseWholeTomanToMinorUnits("0"), null);
    assert.equal(parseWholeTomanToMinorUnits("-10"), null);
  });

  it("maps work log and engagement rate refusal codes", () => {
    assert.equal(
      workLogErrorKey(
        new OpsApiError("taken", 409, undefined, "work_log_day_taken"),
      ),
      "workLogRefusedDayTaken",
    );
    assert.equal(
      workLogErrorKey(
        new OpsApiError("no rate", 400, undefined, "work_log_no_rate"),
      ),
      "workLogRefusedNoRate",
    );
    assert.equal(
      workLogErrorKey(
        new OpsApiError(
          "outside",
          400,
          undefined,
          "work_log_outside_engagement",
        ),
      ),
      "workLogRefusedOutsideEngagement",
    );
    assert.equal(
      workLogErrorKey(
        new OpsApiError(
          "wrong type",
          400,
          undefined,
          "work_log_wrong_engagement_type",
        ),
      ),
      "workLogRefusedWrongEngagementType",
    );
    assert.equal(
      workLogErrorKey(
        new OpsApiError(
          "date taken",
          409,
          undefined,
          "engagement_rate_date_taken",
        ),
      ),
      "workLogRefusedRateDate",
    );
  });
});
