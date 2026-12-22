import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { classifyAttachmentUploadError } from "./transaction-attachments";

describe("classifyAttachmentUploadError", () => {
  it("classifies TimeoutError from timedFetch Error instances as retryable network error", () => {
    const err = new Error("request timed out");
    err.name = "TimeoutError";
    assert.deepEqual(classifyAttachmentUploadError(err, true), {
      key: "networkError",
      retryable: true,
    });
    assert.deepEqual(classifyAttachmentUploadError(err, false), {
      key: "offlineError",
      retryable: true,
    });
  });

  it("classifies 413 and file_too_large as non-retryable transactionFileTooLarge", () => {
    assert.deepEqual(
      classifyAttachmentUploadError(new OpsApiError("too big", 413)),
      { key: "transactionFileTooLarge", retryable: false },
    );
    assert.deepEqual(
      classifyAttachmentUploadError(
        new OpsApiError("too big", 400, undefined, "file_too_large"),
      ),
      { key: "transactionFileTooLarge", retryable: false },
    );
  });

  it("classifies 415 and unsupported_file_type as non-retryable transactionFileType", () => {
    assert.deepEqual(
      classifyAttachmentUploadError(
        new OpsApiError("bad type", 415, undefined, "unsupported_file_type"),
      ),
      { key: "transactionFileType", retryable: false },
    );
  });

  it("classifies plan_limit_reached, transaction_voided, and transaction_core_field_hidden", () => {
    assert.deepEqual(
      classifyAttachmentUploadError(
        new OpsApiError("limit", 403, undefined, "plan_limit_reached"),
      ),
      { key: "planLimitReached", retryable: false },
    );
    assert.deepEqual(
      classifyAttachmentUploadError(
        new OpsApiError("voided", 409, undefined, "expense_voided"),
      ),
      { key: "entryVoidedError", retryable: false },
    );
    assert.deepEqual(
      classifyAttachmentUploadError(
        new OpsApiError("hidden", 400, undefined, "expense_core_field_hidden"),
      ),
      { key: "entryCoreFieldHidden", retryable: false },
    );
  });

  it("classifies 403/404/409 as non-retryable rejection and 503 as retryable failure", () => {
    assert.deepEqual(
      classifyAttachmentUploadError(
        new OpsApiError("forbidden", 403, undefined, "forbidden"),
      ),
      { key: "attachmentUploadRejected", retryable: false },
    );
    assert.deepEqual(
      classifyAttachmentUploadError(
        new OpsApiError("storage down", 503, undefined, "service_unavailable"),
      ),
      { key: "attachmentUploadFailed", retryable: true },
    );
  });
});
