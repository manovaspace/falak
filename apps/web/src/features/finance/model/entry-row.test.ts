import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  ACCOUNT_LABEL_SEPARATORS,
  entryAmountSign,
  entryRowAriaLabel,
  entryRowSlot,
  entryRowStatus,
  entryRowTitle,
  shortenTransferRoute,
  splitAccountLabel,
} from "./entry-row";

describe("entryRowStatus", () => {
  it("returns void for voided entries of every type", () => {
    for (const type of [
      "out",
      "in",
      "transfer",
      "opening",
      "adjustment",
      "reversal",
    ] as const) {
      assert.equal(
        entryRowStatus({
          type,
          recordStatus: "void",
          isOverdue: true,
          status: "partial",
        }),
        "void",
      );
    }
  });

  it("returns null for transfer, opening, adjustment, and reversal when not void", () => {
    for (const type of [
      "transfer",
      "opening",
      "adjustment",
      "reversal",
    ] as const) {
      assert.equal(
        entryRowStatus({
          type,
          recordStatus: "posted",
          isOverdue: true,
          status: "unpaid",
        }),
        null,
      );
    }
  });

  it("returns overdue over partial and unpaid for out and in", () => {
    for (const type of ["out", "in", undefined] as const) {
      assert.equal(
        entryRowStatus({
          type,
          recordStatus: "posted",
          isOverdue: true,
          status: "partial",
        }),
        "overdue",
      );
      assert.equal(
        entryRowStatus({
          type,
          recordStatus: "posted",
          isOverdue: true,
          status: "unpaid",
        }),
        "overdue",
      );
    }
  });

  it("returns paid, partial, or unpaid for non-overdue out and in", () => {
    assert.equal(
      entryRowStatus({
        type: "out",
        recordStatus: "posted",
        isOverdue: false,
        status: "paid",
      }),
      "paid",
    );
    assert.equal(
      entryRowStatus({
        type: "out",
        recordStatus: "posted",
        isOverdue: false,
        status: "partial",
      }),
      "partial",
    );
    assert.equal(
      entryRowStatus({
        type: "in",
        recordStatus: "posted",
        isOverdue: false,
        status: "unpaid",
      }),
      "unpaid",
    );
  });
});

describe("entryAmountSign", () => {
  it("returns U+2212 minus for out and plus for in", () => {
    assert.equal(entryAmountSign({ type: "out" }), "−");
    assert.equal(entryAmountSign({ type: undefined }), "−");
    assert.equal(entryAmountSign({ type: "in" }), "+");
  });

  it("returns empty string for transfer, opening, and reversal", () => {
    assert.equal(entryAmountSign({ type: "transfer" }), "");
    assert.equal(entryAmountSign({ type: "opening" }), "");
    assert.equal(entryAmountSign({ type: "reversal" }), "");
  });

  it("returns minus for adjustment out and plus for adjustment in or absent", () => {
    assert.equal(
      entryAmountSign({ type: "adjustment", adjustmentDirection: "out" }),
      "−",
    );
    assert.equal(
      entryAmountSign({ type: "adjustment", adjustmentDirection: "in" }),
      "+",
    );
    assert.equal(entryAmountSign({ type: "adjustment" }), "+");
  });
});

describe("splitAccountLabel and shortenTransferRoute", () => {
  it("splits using every separator in ACCOUNT_LABEL_SEPARATORS", () => {
    for (const sep of ACCOUNT_LABEL_SEPARATORS) {
      assert.deepEqual(splitAccountLabel(`Holder${sep}Bank`), {
        head: "Holder",
        tail: "Bank",
      });
    }
    assert.deepEqual(splitAccountLabel("صندوق نقدی قارن"), {
      head: "صندوق نقدی قارن",
      tail: "",
    });
  });

  it("drops a shared head and keeps distinguishing tails", () => {
    assert.deepEqual(
      shortenTransferRoute("رستوران فرایتو — سامان", "رستوران فرایتو — ملت"),
      { from: "سامان", to: "ملت" },
    );
  });

  it("normalizes ZWNJ, whitespace, and case when comparing heads", () => {
    assert.deepEqual(
      shortenTransferRoute(
        "رستوران\u200cفرایتو — سامان",
        "رستوران   فرایتو — ملت",
      ),
      { from: "سامان", to: "ملت" },
    );
    assert.deepEqual(
      shortenTransferRoute("Fryto Main - Saman", "fryto   main | Mellat"),
      { from: "Saman", to: "Mellat" },
    );
  });

  it("keeps full names when heads differ or labels have no separator", () => {
    assert.deepEqual(
      shortenTransferRoute("رستوران فرایتو — سامان", "شعبه مرکزی — ملت"),
      { from: "رستوران فرایتو — سامان", to: "شعبه مرکزی — ملت" },
    );
    assert.deepEqual(shortenTransferRoute("صندوق نقدی قارن", "بانک ملت"), {
      from: "صندوق نقدی قارن",
      to: "بانک ملت",
    });
  });

  it("keeps em-dash and does not drop anything when one or both sides are missing", () => {
    assert.deepEqual(shortenTransferRoute(undefined, "رستوران فرایتو — ملت"), {
      from: "—",
      to: "رستوران فرایتو — ملت",
    });
    assert.deepEqual(shortenTransferRoute("رستوران فرایتو — سامان", ""), {
      from: "رستوران فرایتو — سامان",
      to: "—",
    });
    assert.deepEqual(shortenTransferRoute(undefined, undefined), {
      from: "—",
      to: "—",
    });
  });
});

describe("entryRowTitle and entryRowSlot", () => {
  it("falls back to category then type label for out/in, and never duplicates", () => {
    assert.equal(
      entryRowTitle({
        type: "out",
        title: "گوشت",
        categoryLabel: "مواد اولیه",
        typeLabel: "خرید",
      }),
      "گوشت",
    );
    assert.deepEqual(
      entryRowSlot({
        type: "out",
        title: "گوشت",
        categoryLabel: "مواد اولیه",
        typeLabel: "خرید",
      }),
      { kind: "text", text: "مواد اولیه" },
    );

    // Untitled out falls back to category, so slot is null (no duplicate).
    assert.equal(
      entryRowTitle({
        type: "out",
        categoryLabel: "مواد اولیه",
        typeLabel: "خرید",
      }),
      "مواد اولیه",
    );
    assert.equal(
      entryRowSlot({
        type: "out",
        categoryLabel: "مواد اولیه",
        typeLabel: "خرید",
      }),
      null,
    );

    // Title matching category does not duplicate in slot.
    assert.equal(
      entryRowSlot({
        type: "in",
        title: "فروش روزانه",
        categoryLabel: "فروش روزانه",
        typeLabel: "دریافت",
      }),
      null,
    );

    // Untitled out/in without category falls back to type label.
    assert.equal(
      entryRowTitle({
        type: "in",
        typeLabel: "دریافت",
      }),
      "دریافت",
    );
  });

  it("returns minimal type label slot for titled transfers and avoids duplication", () => {
    assert.equal(
      entryRowTitle({
        type: "transfer",
        typeLabel: "انتقال",
      }),
      "انتقال",
    );
    assert.deepEqual(
      entryRowSlot({
        type: "transfer",
        title: "شارژ تنخواه",
        typeLabel: "انتقال",
        fromAccountName: "رستوران فرایتو — سامان",
        toAccountName: "رستوران فرایتو — ملت",
      }),
      { kind: "text", text: "انتقال" },
    );
    assert.equal(
      entryRowSlot({
        type: "transfer",
        title: "انتقال",
        typeLabel: "انتقال",
        fromAccountName: "رستوران فرایتو — سامان",
        toAccountName: "رستوران فرایتو — ملت",
      }),
      null,
    );
    assert.equal(
      entryRowSlot({
        type: "transfer",
        typeLabel: "انتقال",
      }),
      null,
    );
  });

  it("uses type label fallback for opening/adjustment/reversal title and avoids slot duplication", () => {
    // Untitled opening with no category -> title is typeLabel, slot is null.
    assert.equal(
      entryRowTitle({
        type: "opening",
        typeLabel: "مانده اول دوره",
      }),
      "مانده اول دوره",
    );
    assert.equal(
      entryRowSlot({
        type: "opening",
        typeLabel: "مانده اول دوره",
      }),
      null,
    );

    // Untitled opening with category -> title is typeLabel, slot is category.
    assert.equal(
      entryRowTitle({
        type: "opening",
        categoryLabel: "سرمایه",
        typeLabel: "مانده اول دوره",
      }),
      "مانده اول دوره",
    );
    assert.deepEqual(
      entryRowSlot({
        type: "opening",
        categoryLabel: "سرمایه",
        typeLabel: "مانده اول دوره",
      }),
      { kind: "text", text: "سرمایه" },
    );

    // Titled adjustment with no category -> slot falls back to typeLabel.
    assert.deepEqual(
      entryRowSlot({
        type: "adjustment",
        title: "مغایرت صندوق",
        typeLabel: "تعدیل",
      }),
      { kind: "text", text: "تعدیل" },
    );

    // Titled reversal whose title equals typeLabel -> slot is null.
    assert.equal(
      entryRowSlot({
        type: "reversal",
        title: "برگشت",
        typeLabel: "برگشت",
      }),
      null,
    );
  });
});

describe("entryRowAriaLabel", () => {
  it("joins non-empty parts in order with Persian comma in fa", () => {
    assert.equal(
      entryRowAriaLabel({
        locale: "fa",
        typeLabel: "خرید",
        title: "گوشت",
        categoryOrRoute: "مواد اولیه",
        directionLabel: "پرداختی",
        amountLabel: "۱۲۰٬۰۰۰ تومان",
        statusLabel: "نیمه‌پرداخت",
        remainingLabel: "مانده ۵۰٬۰۰۰ تومان",
        dateLabel: "۲ آبان ۱۴۰۵",
        attachmentLabel: "۲ پیوست",
      }),
      "خرید، گوشت، مواد اولیه، پرداختی ۱۲۰٬۰۰۰ تومان، نیمه‌پرداخت، مانده ۵۰٬۰۰۰ تومان، ۲ آبان ۱۴۰۵، ۲ پیوست",
    );
  });

  it("joins non-empty parts in order with English comma and omits empty parts", () => {
    assert.equal(
      entryRowAriaLabel({
        locale: "en",
        typeLabel: "Transfer",
        title: "Transfer",
        categoryOrRoute: "from Saman to Mellat",
        amountLabel: "500,000 Toman",
        dateLabel: "Oct 24, 2026",
      }),
      "Transfer, Transfer, from Saman to Mellat, 500,000 Toman, Oct 24, 2026",
    );
  });
});
