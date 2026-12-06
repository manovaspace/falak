import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  createSavedNotice,
  isSavedNoticeVisible,
  SAVED_NOTICE_MS,
} from "./saved-notice";

describe("inline saved notice", () => {
  it("expires exactly four seconds after the save", () => {
    const notice = createSavedNotice("Saved.", 1_000);

    assert.equal(notice.expiresAt, 1_000 + SAVED_NOTICE_MS);
    assert.equal(isSavedNoticeVisible(notice, 1_000), true);
    assert.equal(
      isSavedNoticeVisible(notice, 1_000 + SAVED_NOTICE_MS - 1),
      true,
      "the notice stays up just before the deadline",
    );
    assert.equal(
      isSavedNoticeVisible(notice, 1_000 + SAVED_NOTICE_MS),
      false,
      "the notice is hidden at the deadline",
    );
  });

  it("accepts an injected clock window and hides a null notice", () => {
    const notice = createSavedNotice("Saved.", 5_000, 1_000);

    assert.equal(isSavedNoticeVisible(null, 0), false);
    assert.equal(isSavedNoticeVisible(notice, 5_500), true);
    assert.equal(isSavedNoticeVisible(notice, 6_000), false);
  });
});
