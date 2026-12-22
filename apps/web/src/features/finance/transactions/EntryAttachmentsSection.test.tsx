import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { Attachment } from "@falak/core/api/generated";
import { waitFor } from "@testing-library/react";
import { messages } from "../../../lib/i18n";
import { OpsApiError, opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
} from "../../../test/render";
import { EntryAttachmentsSection } from "./EntryAttachmentsSection";

const SAMPLE_ATTACHMENT: Attachment = {
  id: "att-1",
  owner_type: "entry",
  owner_id: "entry-1",
  kind: "receipt",
  caption: "رسید",
  original_filename: "receipt.jpg",
  media_type: "image/jpeg",
  size_bytes: 1024,
  sha256: null,
  position: 0,
  created_at: "2026-12-13T10:00:00Z",
  created_by_subject: "u1",
};

describe("EntryAttachmentsSection", () => {
  const origAdd = opsApi.addEntryAttachment.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.addEntryAttachment = origAdd;
  });

  it("retains the failed file and retries on transient 503 failure", async () => {
    let calls = 0;
    let capturedCaption: string | undefined;
    opsApi.addEntryAttachment = async (_id, body) => {
      calls += 1;
      capturedCaption = body.caption;
      if (calls === 1) {
        throw new OpsApiError(
          "storage unavailable",
          503,
          undefined,
          "service_unavailable",
        );
      }
      return SAMPLE_ATTACHMENT;
    };

    const { container } = renderWithProviders(
      <EntryAttachmentsSection
        entryId="entry-1"
        attachments={[]}
        hasReceipt={false}
        canAttach={true}
      />,
    );

    const captionInput = screen.getByLabelText(
      messages.fa.attachmentCaptionLabel,
    );
    fireEvent.change(captionInput, { target: { value: "  رسید خرید  " } });

    const fileInput = container.querySelector(
      'input[type="file"]',
    ) as HTMLInputElement;
    const file = new File(
      [new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10])],
      "receipt.jpg",
      { type: "image/jpeg" },
    );
    fireEvent.change(fileInput, { target: { files: [file] } });

    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.attachmentUploadFailed));
    });

    const retryButton = screen.getByRole("button", {
      name: messages.fa.attachmentRetryUpload,
    });
    fireEvent.click(retryButton);

    await waitFor(() => {
      assert.equal(calls, 2);
      assert.equal(
        screen.queryByText(messages.fa.attachmentUploadFailed),
        null,
      );
    });
    assert.equal(capturedCaption, "رسید خرید");
  });

  it("shows specific non-retryable copy for 415 unsupported_file_type and 413", async () => {
    opsApi.addEntryAttachment = async () => {
      throw new OpsApiError(
        "unsupported",
        415,
        undefined,
        "unsupported_file_type",
      );
    };

    const { container } = renderWithProviders(
      <EntryAttachmentsSection
        entryId="entry-1"
        attachments={[]}
        hasReceipt={false}
        canAttach={true}
      />,
    );

    const fileInput = container.querySelector(
      'input[type="file"]',
    ) as HTMLInputElement;
    const file = new File(
      [new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10])],
      "photo.jpg",
      { type: "image/jpeg" },
    );
    fireEvent.change(fileInput, { target: { files: [file] } });

    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.transactionFileType));
    });
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.attachmentRetryUpload }),
      null,
    );

    opsApi.addEntryAttachment = async () => {
      throw new OpsApiError("too large", 413);
    };
    fireEvent.change(fileInput, { target: { files: [file] } });

    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.transactionFileTooLarge));
    });
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.attachmentRetryUpload }),
      null,
    );
  });

  it("rejects 0-byte files before uploading", async () => {
    let called = false;
    opsApi.addEntryAttachment = async () => {
      called = true;
      return SAMPLE_ATTACHMENT;
    };

    const { container } = renderWithProviders(
      <EntryAttachmentsSection
        entryId="entry-1"
        attachments={[]}
        hasReceipt={false}
        canAttach={true}
      />,
    );

    const fileInput = container.querySelector(
      'input[type="file"]',
    ) as HTMLInputElement;
    const emptyFile = new File([], "empty.jpg", { type: "image/jpeg" });
    fireEvent.change(fileInput, { target: { files: [emptyFile] } });

    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.attachmentUploadRejected));
    });
    assert.equal(called, false);
  });

  it("rejects renamed files whose magic bytes do not match JPEG/PNG/PDF", async () => {
    let called = false;
    opsApi.addEntryAttachment = async () => {
      called = true;
      return SAMPLE_ATTACHMENT;
    };

    const { container } = renderWithProviders(
      <EntryAttachmentsSection
        entryId="entry-1"
        attachments={[]}
        hasReceipt={false}
        canAttach={true}
      />,
    );

    const fileInput = container.querySelector(
      'input[type="file"]',
    ) as HTMLInputElement;
    const fakeJpg = new File(["not-a-real-jpeg"], "fake.jpg", {
      type: "image/jpeg",
    });
    fireEvent.change(fileInput, { target: { files: [fakeJpg] } });

    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.transactionFileType));
    });
    assert.equal(called, false);
  });
});
