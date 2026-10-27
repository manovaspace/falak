import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { toE164IranMobile } from "./phone";

describe("toE164IranMobile", () => {
  it("normalizes the common Iranian mobile spellings", () => {
    for (const input of [
      "09121234567",
      "0912 123 4567",
      "9121234567",
      "989121234567",
      "+989121234567",
      "00989121234567",
      "۰۹۱۲۱۲۳۴۵۶۷",
    ]) {
      assert.equal(toE164IranMobile(input), "+989121234567", input);
    }
  });

  it("rejects numbers that are not Iranian mobiles", () => {
    for (const input of ["", "0912", "02112345678", "+14155550100", "abc"]) {
      assert.equal(toE164IranMobile(input), null, input);
    }
  });
});
