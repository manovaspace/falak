import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { transactionWizardFormDefaults } from "../model/transaction-wizard-form";
import type { WizardDraftState } from "../model/wizard-draft-state";
import {
  type WizardAttachmentInput,
  WizardDraftCoordinator,
  type WizardDraftTransport,
} from "./wizard-draft-coordinator";

function setup() {
  let state: WizardDraftState = {
    version: 1,
    entryType: "out",
    step: 2,
    form: { ...transactionWizardFormDefaults(), amount: "500" },
    itemLines: [],
    installmentsEnabled: false,
    installments: [],
    defaults: { kind: "receipt", caption: "" },
    attachments: [],
    paymentMethodManual: false,
    paidAtManual: false,
  };
  let items: WizardAttachmentInput[] = [];
  const removed = new Set<string>();
  const statuses: Array<{ id: string; status: string; error?: unknown }> = [];
  let revision = 0;
  const calls: Array<{ kind: string; body: unknown }> = [];
  const transport: WizardDraftTransport = {
    create: async (body) => {
      calls.push({ kind: "create", body });
      return { id: body.draft_id, draft_revision: ++revision };
    },
    update: async (_id, body) => {
      calls.push({ kind: "update", body });
      return { id: "draft", draft_revision: ++revision };
    },
    upload: async (_id, body) => {
      calls.push({ kind: "upload", body });
      return { id: body.attachment_id, draft_revision: ++revision };
    },
    patch: async (_id, id, body) => {
      calls.push({ kind: "patch", body });
      return { id, draft_revision: ++revision };
    },
    remove: async (_id, id, body) => {
      calls.push({ kind: "remove", body: { id, ...body } });
      revision += 1;
    },
    post: async (_id, body) => {
      calls.push({ kind: "post", body });
      return { id: "draft" };
    },
    discard: async () => {
      calls.push({ kind: "discard", body: null });
    },
  };
  let sequence = 0;
  const coordinator = new WizardDraftCoordinator(
    "draft",
    transport,
    {
      state: () => state,
      attachments: () => items,
      removed: () => [...removed],
      uploaded: (id, serverId) => {
        const item = items.find((item) => item.id === id);
        if (item) item.serverId = serverId;
        else removed.add(serverId);
      },
      removedAcknowledged: (id) => {
        removed.delete(id);
      },
      status: (id, status, error) => {
        statuses.push({ id, status, error });
      },
      saved: () => {},
    },
    () => `operation-${++sequence}`,
  );
  return {
    coordinator,
    calls,
    transport,
    removed,
    statuses,
    edit: (update: Partial<WizardDraftState>) => {
      state = { ...state, ...update };
    },
    setItems: (next: WizardAttachmentInput[]) => {
      items = next;
      state.attachments = next.map(({ id }) => ({ id }));
    },
    attach: () => {
      items = [
        {
          id: "attachment",
          file: new File(["pdf"], "file.pdf"),
          kind: "receipt",
          caption: "",
        },
      ];
      state.attachments = [{ id: "attachment" }];
    },
    remove: () => {
      items = [];
      state.attachments = [];
    },
    missing: () => {
      items = [{ id: "missing", kind: "receipt", caption: "" }];
      state.attachments = [{ id: "missing" }];
    },
  };
}

describe("wizard draft write coordinator", () => {
  it("permits correction after a definitive posting refusal", async () => {
    const test = setup();
    const post = test.transport.post;
    test.transport.post = async () => {
      throw new OpsApiError("Invalid amount", 400);
    };
    await assert.rejects(test.coordinator.post());
    assert.equal(test.coordinator.postingUnresolved, false);
    test.edit({ step: 1 });
    await test.coordinator.flush();
    test.transport.post = post;
    await test.coordinator.post();
    assert.equal(test.calls.at(-1)?.kind, "post");
  });

  it("keeps missing files in the manifest and blocks posting until removal", async () => {
    const test = setup();
    test.missing();
    await assert.rejects(test.coordinator.post(), /file is unavailable/);
    assert.equal(
      test.calls.some((call) => call.kind === "post"),
      false,
    );
    test.remove();
    await test.coordinator.post();
    assert.deepEqual(
      (test.calls.at(-1)?.body as { attachment_ids: string[] } | undefined)
        ?.attachment_ids,
      [],
    );
  });
  it("retries the identical create request after a lost response, then saves newer edits", async () => {
    const test = setup();
    const create = test.transport.create;
    let failed = false;
    test.transport.create = async (body) => {
      const result = await create(body);
      if (!failed) {
        failed = true;
        throw new TypeError("Failed to fetch");
      }
      return result;
    };
    await assert.rejects(test.coordinator.flush());
    test.edit({ step: 1 });
    await test.coordinator.flush();
    assert.deepEqual(test.calls[0]?.body, test.calls[1]?.body);
    assert.equal(test.calls[2]?.kind, "update");
  });

  it("does not post after an upload failure and retries the frozen upload payload", async () => {
    const test = setup();
    test.attach();
    const upload = test.transport.upload;
    let failed = false;
    test.transport.upload = async (id, body) => {
      const result = await upload(id, body);
      if (!failed) {
        failed = true;
        throw new TypeError("Failed to fetch");
      }
      return result;
    };
    await assert.rejects(test.coordinator.post());
    assert.equal(
      test.calls.some((call) => call.kind === "post"),
      false,
    );
    await test.coordinator.post();
    const uploads = test.calls.filter((call) => call.kind === "upload");
    assert.deepEqual(uploads[0]?.body, uploads[1]?.body);
    assert.equal(test.calls.filter((call) => call.kind === "create").length, 1);
    assert.equal(test.calls.filter((call) => call.kind === "post").length, 1);
  });

  it("deletes a file removed while its upload completes before posting", async () => {
    const test = setup();
    test.attach();
    const upload = test.transport.upload;
    test.transport.upload = async (id, body) => {
      test.remove();
      return upload(id, body);
    };
    await test.coordinator.post();
    assert.deepEqual(
      test.calls.map((call) => call.kind),
      ["create", "upload", "update", "remove", "post"],
    );
    assert.deepEqual(
      (test.calls.at(-1)?.body as { attachment_ids: string[] } | undefined)
        ?.attachment_ids,
      [],
    );
  });

  it("replays a frozen post after a lost response without new writes", async () => {
    const test = setup();
    const post = test.transport.post;
    let failed = false;
    test.transport.post = async (id, body) => {
      const result = await post(id, body);
      if (!failed) {
        failed = true;
        throw new TypeError("Failed to fetch");
      }
      return result;
    };
    await assert.rejects(test.coordinator.post());
    assert.equal(test.coordinator.postingUnresolved, true);
    await assert.rejects(test.coordinator.discard());
    await test.coordinator.post();
    assert.deepEqual(
      test.calls.map((call) => call.kind),
      ["create", "post", "post"],
    );
    assert.deepEqual(test.calls[1]?.body, test.calls[2]?.body);
  });

  it("keeps a failed deletion queued and prevents posting", async () => {
    const test = setup();
    await test.coordinator.flush();
    test.removed.add("gone");
    const remove = test.transport.remove;
    let failed = false;
    test.transport.remove = async (id, attachmentId, body) => {
      await remove(id, attachmentId, body);
      if (!failed) {
        failed = true;
        throw new TypeError("Failed to fetch");
      }
    };
    await assert.rejects(test.coordinator.post());
    assert.equal(test.removed.has("gone"), true);
    await test.coordinator.post();
    const deletions = test.calls.filter((call) => call.kind === "remove");
    assert.deepEqual(deletions[0]?.body, deletions[1]?.body);
  });

  it("clears a stale pending upload when the failed item is removed before the next flush", async () => {
    const test = setup();
    const firstFile = new File(["pdf-1"], "first.pdf");
    const secondFile = new File(["pdf-2"], "second.pdf");
    test.setItems([
      { id: "att-1", file: firstFile, kind: "receipt", caption: "" },
    ]);

    const upload = test.transport.upload;
    const uploadError = new OpsApiError("Too large", 413);
    const attemptedIds: string[] = [];
    test.transport.upload = async (id, body) => {
      attemptedIds.push(body.attachment_id);
      if (body.attachment_id === "att-1") {
        throw uploadError;
      }
      return upload(id, body);
    };

    await assert.rejects(
      test.coordinator.flush(),
      (err) => err === uploadError,
    );
    assert.deepEqual(
      test.statuses.filter((entry) => entry.id === "att-1"),
      [
        { id: "att-1", status: "uploading", error: undefined },
        { id: "att-1", status: "error", error: uploadError },
      ],
    );

    test.setItems([
      { id: "att-2", file: secondFile, kind: "receipt", caption: "" },
    ]);
    await test.coordinator.flush();

    assert.deepEqual(attemptedIds, ["att-1", "att-2"]);
    const uploads = test.calls.filter((call) => call.kind === "upload");
    assert.equal(uploads.length, 1);
    assert.equal(
      (uploads[0]?.body as { attachment_id: string } | undefined)
        ?.attachment_id,
      "att-2",
    );
    assert.equal(
      test.statuses.some(
        (entry) => entry.id === "att-2" && entry.status === "error",
      ),
      false,
    );
  });

  it("discards cleanly after a failed upload without retrying the failed upload", async () => {
    const test = setup();
    const file = new File(["pdf"], "bad.pdf");
    test.setItems([{ id: "att-1", file, kind: "receipt", caption: "" }]);

    let uploadAttempts = 0;
    test.transport.upload = async () => {
      uploadAttempts += 1;
      throw new OpsApiError("Upload failed", 500);
    };

    await assert.rejects(test.coordinator.flush());
    assert.equal(uploadAttempts, 1);

    await test.coordinator.discard();
    assert.equal(uploadAttempts, 1);
    assert.equal(
      test.calls.some((call) => call.kind === "discard"),
      true,
    );
  });

  it("allows force-discarding when postingUnresolved is true", async () => {
    const test = setup();
    const origPost = test.transport.post;
    test.transport.post = async (id, body) => {
      await origPost(id, body);
      throw new TypeError("Failed to fetch");
    };

    await assert.rejects(test.coordinator.post());
    assert.equal(test.coordinator.postingUnresolved, true);

    await test.coordinator.discard({ force: true });
  });
});
