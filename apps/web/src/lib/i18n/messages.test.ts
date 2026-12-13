import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { accessRequests } from "./copy/access-requests";
import { accessReview } from "./copy/access-review";
import { advances } from "./copy/advances";
import { assets } from "./copy/assets";
import { chequeBooks } from "./copy/cheque-books";
import { chequeCalendar } from "./copy/cheque-calendar";
import { chequeTransitions } from "./copy/cheque-transitions";
import { cheques } from "./copy/cheques";
import { employeeParty } from "./copy/employee-party";
import { financeImports } from "./copy/finance-imports";
import { financeReports } from "./copy/finance-reports";
import { guarantees } from "./copy/guarantees";
import { offboarding } from "./copy/offboarding";
import { payslips } from "./copy/payslips";
import { purchasesLinking } from "./copy/purchases-linking";
import { sales } from "./copy/sales";
import { tipsPayout } from "./copy/tips-payout";
import { workLogs } from "./copy/work-logs";
import { copyAreas, messages } from "./messages";

// The merged catalog before it was split (lib/i18n.tsx, 1,531 keys). The hash is SHA-256 of the
// rows [key, fa, en], sorted by key, as JSON. It was generated from that file before the file was deleted.
const PRE_SPLIT_KEY_COUNT = 1528;
// Re-pinned 2026-12-07 for the deliberate accountRoleForbidden copy change (#1103): the
// developer role is set only by Manova staff. The previous digest reproduces with the old text.
// Re-pinned 2026-12-10 for #1249: removed duplicate expenseStatusPaid/Partial/Unpaid keys.
// Re-pinned 2026-12-13: updated leftover "expense" UI copy to transaction terminology.
const PRE_SPLIT_SHA256 =
  "8b5d93f79860b7e86c2faf0ae862b4e4b4adbd859a92a41abf7cff7d5c5615cf";

// Keys added after the split (the OpenWorkspaceForm strings and audit-210). They are not part of the pre-split hash.
const ADDED_AFTER_SPLIT = [
  "attachmentMissingFile",
  "attachmentProcessingFailed",
  "attachmentPreviewFailed",
  "attachmentPreviewLoading",
  "attachmentPrepareDocument",
  "attachmentDocumentLoading",
  "attachmentDocumentFailed",
  "attachmentDocumentReady",
  "attachmentFileBadge",
  "attachmentDefaultsToggle",
  "attachmentRetryUpload",
  "attachmentRetryShort",
  "attachmentRetryPreview",
  "attachmentInheritedBadge",
  "attachmentPreviewNamed",
  "wizardDraftSaving",
  "wizardDraftSaved",
  "wizardDraftSaveFailed",
  "wizardDraftConflict",
  "wizardDraftReload",
  "wizardPostingUnresolved",
  "notificationBellLabel",
  "notificationTitle",
  "notificationMarkAllRead",
  "notificationAllMarkedRead",
  "notificationMarkReadFailed",
  "notificationEmptyTitle",
  "notificationEmptyHint",
  "notificationUnreadLabel",
  "notificationStockAlertsSection",
  "notificationKindDiscrepancy",
  "notificationKindAccessRequest",
  "notificationDiscrepancyOpened",
  "notificationDiscrepancyAssigned",
  "notificationDiscrepancyOverdue",
  "notificationAccessRequested",
  "notificationGeneric",
  "openDiscrepancies",
  "unreconciledAccounts",
  "unclosedDayCloses",
  "needsAttentionLoadError",
  "workspaceAddressLabel",
  "workspaceAddressInvalid",
  "workspaceOpenButton",
  "setConsumeDetails",
  "partialTransactionNotice",
  "auditActionStaffTenantDomainRetry",
  "auditActionAccessRequestResolved",
  "reconcileStartAction",
  "reconcileSheetTitle",
  "reconcileSystemBalance",
  "reconcileCountedBalance",
  "reconcileCountedHint",
  "reconcileDifference",
  "reconcileDiffClean",
  "reconcileDiffSurplus",
  "reconcileDiffShortage",
  "reconcileReason",
  "reconcileReasonRequired",
  "reconcileSubmitAction",
  "reconcileConfirmTitle",
  "reconcileConfirmBody",
  "reconcileConfirmAmount",
  "reconcileConfirmAction",
  "reconcileSavedClean",
  "reconcileSavedWithDiff",
  "reconcileViewDiscrepancy",
  "reconcileHistorySection",
  "reconcileHistoryEmpty",
  "reconcileRecordedBy",
  "reconcileDiscrepancyResolvedBadge",
  "reconcileTipBoxNotice",
  "reconcileSaveFailed",
  "reconcileTipBoxForbidden",
  "reconcileForbidden",
  "accountsStaleFilterLabel",
  "accountsStaleAny",
  "accountsStaleOption",
  "accountsStaleChip",
  "accountsSortName",
  "accountsSortOldestReconciled",
  // The sales area was added after the split; its keys are checked by the same fa/en rules.
  ...Object.keys(sales.fa),
  // The cheque register copy was added after the split.
  ...Object.keys(cheques.fa),
  // The finance reports copy was added after the split.
  ...Object.keys(financeReports.fa),
  // The finance imports copy was added after the split.
  ...Object.keys(financeImports.fa),
  "discrepancyNavTitle",
  "discrepancyTitle",
  "discrepancyDetailTitle",
  "discrepancySourcesTitle",
  "discrepancyResultingRefsTitle",
  "discrepancyHistorySection",
  "discrepancyNextAction",
  "discrepancyResolvedSaved",
  "discrepancyDismissedSaved",
  "discrepancyNoNext",
  "discrepancyEmptyTitle",
  "discrepancyEmptyHint",
  "discrepancyNoMatch",
  "discrepancyNotFound",
  "discrepancySelfClosedBadge",
  "discrepancySearchPlaceholder",
  "discrepancyLoadFailed",
  "discrepancyRestrictedSource",
  "discrepancyFilterSheetTitle",
  "discrepancyFilterStatus",
  "discrepancyFilterKind",
  "discrepancyFilterModule",
  "discrepancyFilterSite",
  "discrepancyFilterAssignee",
  "discrepancyFilterDue",
  "discrepancyFilterSort",
  "discrepancySiteAll",
  "discrepancyStatusOpen",
  "discrepancyStatusResolved",
  "discrepancyStatusDismissed",
  "discrepancyStatusAll",
  "discrepancyDueOverdue",
  "discrepancyDueToday",
  "discrepancyDueUpcoming",
  "discrepancyDueAll",
  "discrepancySortOldest",
  "discrepancySortNewest",
  "discrepancySortDueAsc",
  "discrepancySortDifferenceDesc",
  "discrepancyNoAssignee",
  "discrepancyNoDueDate",
  "discrepancyKindQuantityShort",
  "discrepancyKindQuantityOver",
  "discrepancyKindPriceVariance",
  "discrepancyKindUnbilledReceive",
  "discrepancyKindCashOverShort",
  "discrepancyKindSettlementMismatch",
  "discrepancyKindReconciliationDifference",
  "discrepancyKindChequeBounced",
  "discrepancyKindAssetCountDifference",
  "discrepancyResolutionCorrected",
  "discrepancyResolutionExplained",
  "discrepancyResolutionWrittenOff",
  "discrepancyResolutionDismissed",
  "discrepancyResolutionKind",
  "discrepancyResolutionChoose",
  "discrepancyResolutionNote",
  "discrepancyResolutionNotePlaceholder",
  "discrepancyDismissReason",
  "discrepancyResolveSubmit",
  "discrepancyDismissSubmit",
  "discrepancyChoiceRequired",
  "discrepancyNoteRequired",
  "discrepancyAlreadyClosed",
  "discrepancyActionFailed",
  "discrepancyDetectedAt",
  "discrepancyKind",
  "discrepancyStatus",
  "discrepancySite",
  "discrepancyExpected",
  "discrepancyActual",
  "discrepancyDifference",
  "discrepancyAssignedRole",
  "discrepancyAssignee",
  "discrepancyDueOn",
  "discrepancyClearAssignee",
  "discrepancyClearDueDate",
  "discrepancySaveAssignment",
  "discrepancyAssignmentSaved",
  "discrepancyResolvedMeta",
  "discrepancyResolvedBy",
  "discrepancyResolvedAt",
  "discrepancyHistoryOpened",
  "discrepancyHistoryReassigned",
  "discrepancyHistoryDueChanged",
  "discrepancyHistoryResolved",
  "discrepancyHistoryDismissed",
  "discrepancyHistoryAutoClosed",
  "discrepancySiteUnknown",
  ...Object.keys(accessReview.fa),
  ...Object.keys(offboarding.fa),
  ...Object.keys(accessRequests.fa),
  ...Object.keys(chequeTransitions.fa),
  ...Object.keys(chequeBooks.fa),
  ...Object.keys(chequeCalendar.fa),
  ...Object.keys(guarantees.fa),
  ...Object.keys(employeeParty.fa),
  ...Object.keys(payslips.fa),
  ...Object.keys(workLogs.fa),
  ...Object.keys(tipsPayout.fa),
  ...Object.keys(advances.fa),
  ...Object.keys(assets.fa),
  "fieldReadOnlyHint",
  "clearSearch",
  "unitConversionsTitle",
  "unitConversionsEmpty",
  "unitConversionAdd",
  "unitConversionSupplier",
  "unitConversionSupplierUnit",
  "unitConversionSupplierUnitPlaceholder",
  "unitConversionFactor",
  "unitConversionDelete",
  "entryDirectionIn",
  "entryDirectionOut",
  "entryRouteAria",
  ...Object.keys(purchasesLinking.fa),
  "referenceNo",
  "referenceNoPlaceholder",
  "duplicateReferenceNoError",
  "installmentScheduleToggle",
  "installmentScheduleHint",
  "installmentDueDate",
  "installmentAmount",
  "installmentAdd",
  "installmentRemove",
  "installmentSumMismatch",
  "installmentInvalidRow",
  "installmentScheduleTitle",
  "installmentNumberPrefix",
  "installmentPaidLabel",
  "installmentRemainingLabel",
  "creditAllocationsTitle",
  "allocateCreditToBill",
  "allocateCreditTitle",
  "allocateCreditSubtitle",
  "creditAllocationAvailable",
  "creditAllocationSelectBill",
  "creditAllocationNoOpenBills",
  "creditAllocationAmount",
  "creditAllocationMaxHint",
  "creditAllocationExceedsMax",
  "creditAllocationAmountRequired",
  "creditAllocationSubmit",
  "creditAllocatedToBill",
  "creditAllocatedFromEntry",
  "creditAllocationsLoadFailed",
  "stepEntryType",
  "stepEntryTypeSubtitle",
  "entryTypeOutDesc",
  "entryTypeInDesc",
  "entryTypeTransferDesc",
  "entryTypeNoPermission",
  "attachmentsLimit",
  "attachmentDefaultsTitle",
  "attachmentDefaultsHint",
  "attachmentKindLabel",
  "attachmentKindSheetTitle",
  "attachmentKindReceiptDesc",
  "attachmentKindOtherDesc",
  "attachmentDeleteTitle",
  "attachmentDeleteBody",
  "attachmentCountBadge",
  "uploadMobileHint",
  "attachmentDeleteNamedBody",
  "attachmentCapacityBadge",
  "attachmentPdfBadge",
  "attachmentOpenDocument",
  "attachmentBackToStep",
  "attachmentProcessing",
  "attachmentOverrideBadge",
  "attachmentResetDefault",
  "attachmentUploading",
  "attachmentUploadFailed",
  "attachmentUploadRejected",
  "attachmentSavedBadge",
];

type Area = { fa: Record<string, string>; en: Record<string, string> };
const areas = copyAreas as unknown as Record<string, Area>;
const fa = messages.fa as Record<string, string>;
const en = messages.en as Record<string, string>;

const copyDir = path.join(__dirname, "copy");
const kebabToCamel = (name: string) =>
  name.replace(/-([a-z])/g, (_, c: string) => c.toUpperCase());

describe("copy catalog areas", () => {
  it("lists every file in lib/i18n/copy/ in copyAreas, and no other", () => {
    const files = fs
      .readdirSync(copyDir)
      .filter((f) => f.endsWith(".ts"))
      .map((f) => kebabToCamel(f.replace(/\.ts$/, "")))
      .sort();
    assert.deepEqual(files, Object.keys(areas).sort());
  });

  it("gives every area the same keys in fa and en", () => {
    for (const [name, area] of Object.entries(areas)) {
      assert.deepEqual(
        Object.keys(area.fa).sort(),
        Object.keys(area.en).sort(),
        `${name}: fa and en keys differ`,
      );
    }
  });

  it("puts no key in two areas", () => {
    const owner = new Map<string, string>();
    for (const [name, area] of Object.entries(areas)) {
      for (const key of Object.keys(area.fa)) {
        assert.ok(
          !owner.has(key),
          `${key} is in ${owner.get(key)} and ${name}`,
        );
        owner.set(key, name);
      }
    }
  });
});

describe("merged messages", () => {
  it("has the same key set in fa and en", () => {
    assert.deepEqual(Object.keys(fa).sort(), Object.keys(en).sort());
  });

  it("has every pre-split key with the same fa and en values", () => {
    const keys = Object.keys(en)
      .filter((k) => !ADDED_AFTER_SPLIT.includes(k))
      .sort();
    assert.equal(keys.length, PRE_SPLIT_KEY_COUNT);
    const rows = keys.map((k) => [k, fa[k], en[k]]);
    const digest = createHash("sha256")
      .update(JSON.stringify(rows), "utf8")
      .digest("hex");
    assert.equal(
      digest,
      PRE_SPLIT_SHA256,
      "the pre-split key set or copy changed; update PRE_SPLIT_* only for a deliberate copy change",
    );
  });

  it("has Persian and English copy for the keys added after the split", () => {
    for (const key of ADDED_AFTER_SPLIT) {
      assert.equal(typeof fa[key], "string", `fa.${key}`);
      assert.equal(typeof en[key], "string", `en.${key}`);
    }
  });
});
