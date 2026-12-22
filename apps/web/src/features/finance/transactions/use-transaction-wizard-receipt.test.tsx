import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { act } from "@testing-library/react";
import { cleanup, renderWithProviders } from "../../../test/render";
import type { WizardAttachment } from "../model/transaction-attachments";
import { useTransactionWizardReceipt } from "./use-transaction-wizard-receipt";

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((done) => {
    resolve = done;
  });
  return { promise, resolve };
}

let receipt!: ReturnType<typeof useTransactionWizardReceipt>;
function Harness({
  processFile,
}: {
  processFile?: (file: File) => Promise<File>;
}) {
  receipt = useTransactionWizardReceipt({ markDirty: () => {}, processFile });
  return null;
}
const pdf = (name: string) =>
  new File(["%PDF"], name, { type: "application/pdf" });

function serverItem(id = crypto.randomUUID()): WizardAttachment {
  return {
    id,
    serverId: id,
    name: "document.pdf",
    size: 4,
    mimeType: "application/pdf",
    status: "saved",
  };
}

describe("wizard attachment ownership", () => {
  afterEach(cleanup);

  it("reserves queued selections before another render and keeps UUID identities", async () => {
    const gate = deferred<File>();
    let calls = 0;
    renderWithProviders(
      <Harness
        processFile={(file) =>
          ++calls === 1 ? gate.promise : Promise.resolve(file)
        }
      />,
    );
    let first!: Promise<void>;
    let second!: Promise<void>;
    act(() => {
      first = receipt.handleFilesProcess([pdf("first.pdf")]);
      second = receipt.handleFilesProcess([pdf("second.pdf")]);
      assert.equal(receipt.attachmentsRef.current.length, 2);
    });
    await act(async () => {
      gate.resolve(pdf("first.pdf"));
      await Promise.all([first, second]);
    });
    assert.deepEqual(
      receipt.attachmentsRef.current.map((item) => item.name),
      ["first.pdf", "second.pdf"],
    );
    assert.equal(new Set(receipt.attachments.map((item) => item.id)).size, 2);
    for (const item of receipt.attachments)
      assert.match(item.id, /^[0-9a-f-]{36}$/);
  });

  it("does not advance editRevision for transient acknowledgements or previews", () => {
    const item = serverItem();
    renderWithProviders(<Harness />);
    act(() => receipt.hydrateFromServer([item]));
    const revision = receipt.editRevision;
    act(() => {
      receipt.updateAttachmentStatus(item.id, "uploading");
      receipt.setAttachmentServerId(item.id, item.serverId!);
      receipt.setAttachmentPreviewStatus(item.id, "loading");
    });
    assert.equal(receipt.editRevision, revision);
    act(() => receipt.setAttachmentCaptionOverride(item.id, "new caption"));
    assert.equal(receipt.editRevision, revision + 1);
  });

  it("preserves defaults and explicit blank overrides during hydration", () => {
    const inherited = serverItem();
    const custom = {
      ...serverItem(),
      kindOverride: "receipt" as const,
      captionOverride: "",
    };
    renderWithProviders(<Harness />);
    act(() =>
      receipt.hydrateFromServer([inherited, custom], {
        kind: "other",
        caption: "Contract",
      }),
    );
    assert.equal(receipt.resolveCaption(inherited), "Contract");
    assert.equal(receipt.resolveCaption(custom), "");
    act(() => receipt.updateDefaultCaption("Changed"));
    assert.equal(
      receipt.resolveCaption(receipt.attachmentsRef.current[0]!),
      "Changed",
    );
    assert.equal(
      receipt.resolveCaption(receipt.attachmentsRef.current[1]!),
      "",
    );
    assert.equal(
      receipt.getSerializableSnapshot().attachments[1]!.captionOverride,
      "",
    );
  });

  it("retains removal when an upload finishes after the card disappears", () => {
    const item = {
      ...serverItem(),
      serverId: undefined,
      status: "uploading" as const,
    };
    renderWithProviders(<Harness />);
    act(() => receipt.hydrateFromServer([item]));
    act(() => receipt.removeAttachment(item.id));
    assert.equal(receipt.removalsRef.current.get(item.id)?.uploadPending, true);
    act(() => receipt.setAttachmentServerId(item.id, item.id, 0));
    assert.equal(receipt.attachmentsRef.current.length, 0);
    assert.deepEqual(receipt.removalsRef.current.get(item.id), {
      id: item.id,
      serverId: item.id,
      uploadPending: false,
    });
    assert.deepEqual(receipt.removedServerIdsRef.current, [item.id]);
  });

  it("keeps edits made during an upload ready after the old acknowledgement", () => {
    const item = { ...serverItem(), serverId: undefined, localRevision: 0 };
    renderWithProviders(<Harness />);
    act(() => receipt.hydrateFromServer([item]));
    act(() => receipt.setAttachmentCaptionOverride(item.id, "edited"));
    act(() => receipt.setAttachmentServerId(item.id, item.id, 0));
    assert.equal(receipt.attachmentsRef.current[0]?.status, "ready");
    assert.equal(receipt.attachmentsRef.current[0]?.captionOverride, "edited");
  });

  it("does not append work after unmount during compression", async () => {
    const gate = deferred<File>();
    const view = renderWithProviders(
      <Harness processFile={() => gate.promise} />,
    );
    let pending!: Promise<void>;
    act(() => {
      pending = receipt.handleFilesProcess([pdf("late.pdf")]);
    });
    view.unmount();
    gate.resolve(pdf("late.pdf"));
    await pending;
    assert.equal(receipt.attachmentsRef.current[0]?.status, "processing");
  });

  it("revokes a preview that arrives after removal", () => {
    const original = URL.revokeObjectURL;
    const revoked: string[] = [];
    URL.revokeObjectURL = (url) => {
      revoked.push(url);
    };
    try {
      const item = serverItem();
      renderWithProviders(<Harness />);
      act(() => receipt.hydrateFromServer([item]));
      act(() => receipt.removeAttachment(item.id));
      act(() => receipt.setAttachmentPreviewUrl(item.id, "blob:late"));
      assert.deepEqual(revoked, ["blob:late"]);
    } finally {
      URL.revokeObjectURL = original;
    }
  });
});
