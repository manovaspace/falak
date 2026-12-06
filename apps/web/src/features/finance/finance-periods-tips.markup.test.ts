import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import finance from "../../modules/finance/manifest";

// Source-level checks, like finance-pages.markup.test.ts: the pages call client
// hooks and render through the kit, so gating and wiring are asserted on source.
function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

const periods = read("./FinancePeriodsPage.tsx");
const tips = read("./FinanceTipsPage.tsx");

describe("fiscal periods page", () => {
  it("gates close and reopen on their own permissions", () => {
    assert.match(periods, /permissions\.has\("finance\.periods\.close"\)/);
    assert.match(periods, /permissions\.has\("finance\.periods\.reopen"\)/);
    assert.match(periods, /\{canClose \? \(/);
    assert.match(periods, /\{canReopen \? \(/);
  });

  it("labels the inputs as Jalali and sends no date conversion", () => {
    assert.match(periods, /t\("periodJalaliYear"\)/);
    assert.match(periods, /t\("periodJalaliMonth"\)/);
    assert.doesNotMatch(
      periods,
      /toJalali|toGregorian|jalaali|Intl\.DateTimeFormat/,
    );
  });

  it("maps the refusal to a localized message, never raw server text", () => {
    assert.match(periods, /t\(apiErrorMessageKey\(error\)\)/);
    assert.match(periods, /role="alert"/);
  });

  it("uses the generated client hooks and no new backend route", () => {
    const hooks = read("./api/finance-periods.ts");
    assert.match(hooks, /opsApi\.closeFiscalPeriod\(year, month\)/);
    assert.match(hooks, /opsApi\.reopenFiscalPeriod\(year, month\)/);
  });
});

describe("tips page", () => {
  it("gates the payout form on sales.tips.payout", () => {
    assert.match(tips, /permissions\.has\("sales\.tips\.payout"\)/);
    assert.match(tips, /\{canPay \? \(/);
  });

  it("sends a cash person payout with a stable idempotency key and no amount", () => {
    const formModel = read("./model/tip-payout-form.ts");
    assert.match(formModel, /pool: "person"/);
    assert.match(formModel, /kind: "cash"/);
    assert.match(tips, /idempotencyKey: idempotencyKey\.current/);
    assert.equal(
      /\bamount_minor\s*:|\bamount\s*:\s*[a-z]/.test(
        tips.split("payout.mutateAsync")[1] ?? "",
      ),
      false,
    );
  });

  it("reloads balances through the mutation hook and shows a localized message", () => {
    const hooks = read("./api/tips.ts");
    assert.match(hooks, /invalidateQueries/);
    assert.match(tips, /apiErrorMessageKey\(error\)/);
  });
});

describe("finance manifest links", () => {
  it("adds periods and tips as sections with the matching permissions", () => {
    const periodsSection = finance.sections.find((s) => s.key === "periods");
    const tipsSection = finance.sections.find((s) => s.key === "tips");
    assert.equal(periodsSection?.path, "/finance/periods");
    assert.equal(periodsSection?.permission, "finance.periods.close");
    assert.deepEqual(periodsSection?.extraPermissions, [
      "finance.periods.reopen",
    ]);
    assert.equal(tipsSection?.path, "/finance/tips");
    assert.equal(tipsSection?.permission, "sales.tips.payout");
    assert.deepEqual(tipsSection?.extraPermissions, ["sales.day_close.read"]);
  });
});

describe("finance routes", () => {
  it("both routes render their page component", () => {
    assert.match(
      read("../../app/(ops)/finance/periods/page.tsx"),
      /FinancePeriodsPage/,
    );
    assert.match(
      read("../../app/(ops)/finance/tips/page.tsx"),
      /FinanceTipsPage/,
    );
  });
});
