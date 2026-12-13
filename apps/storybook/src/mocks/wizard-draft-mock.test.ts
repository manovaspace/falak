import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  IMAGE_ATTACHMENT_ID,
  makeWizardMockState,
  mockReceiptFile,
  WizardDraftMock,
} from "./wizard-draft-mock";

const DRAFT_ID = "d1320000-0000-4000-8000-000000000010";
const BASE = `http://falak.storybook.local/api/v1/expenses/drafts`;
function request(
  mock: WizardDraftMock,
  path: string,
  method = "GET",
  body?: unknown,
) {
  return mock.handle(new URL(`${BASE}${path}`), {
    method,
    ...(body
      ? {
          body: JSON.stringify(body),
          headers: { "Content-Type": "application/json" },
        }
      : {}),
  });
}
async function create(
  mock: WizardDraftMock,
  attachments = [{ id: IMAGE_ATTACHMENT_ID }],
) {
  const state = makeWizardMockState({ attachments });
  const response = await request(mock, "", "POST", {
    draft_id: DRAFT_ID,
    wizard_state: state,
  });
  assert.equal(response?.status, 201);
  return state;
}

describe("Storybook wizard draft mock", () => {
  it("restores defaults and explicit blank overrides without mutating shared fixtures", async () => {
    const mock = new WizardDraftMock({ restore: true });
    const response = await request(mock, "");
    const page = await response!.json();
    assert.equal(page.items.length, 1);
    assert.equal(page.items[0].wizard_state.defaults.kind, "other");
    assert.equal(page.items[0].wizard_state.attachments[1].captionOverride, "");
    assert.equal(page.items[0].attachments[1].caption, "");
    const fresh = await request(new WizardDraftMock(), "");
    assert.equal((await fresh!.json()).total, 0);
  });

  it("replays create and update responses and rejects changed payloads", async () => {
    const mock = new WizardDraftMock();
    const state = await create(mock);
    const replay = await request(mock, "", "POST", {
      draft_id: DRAFT_ID,
      wizard_state: state,
    });
    assert.equal(replay?.status, 200);
    const changed = structuredClone(state);
    changed.form.title = "Changed";
    assert.equal(
      (
        await request(mock, "", "POST", {
          draft_id: DRAFT_ID,
          wizard_state: changed,
        })
      )?.status,
      409,
    );
    const body = {
      expected_revision: 1,
      operation_id: "update-1",
      wizard_state: changed,
    };
    const first = await request(mock, `/${DRAFT_ID}`, "PUT", body);
    const second = await request(mock, `/${DRAFT_ID}`, "PUT", body);
    assert.equal((await first!.json()).draft_revision, 2);
    assert.equal((await second!.json()).draft_revision, 2);
    assert.equal(
      (
        await request(mock, `/${DRAFT_ID}`, "PUT", {
          ...body,
          operation_id: "update-2",
        })
      )?.status,
      409,
    );
  });

  it("parses multipart bytes, returns files, and posts exactly once", async () => {
    const mock = new WizardDraftMock();
    await create(mock);
    const form = new FormData();
    form.set("file", mockReceiptFile());
    form.set("attachment_id", IMAGE_ATTACHMENT_ID);
    form.set("expected_revision", "1");
    form.set("operation_id", "upload-1");
    form.set("kind", "other");
    form.set("caption", "Delivery");
    form.set("position", "0");
    const encoded = new Request(`${BASE}/${DRAFT_ID}/attachments`, {
      method: "POST",
      body: form,
    });
    const bytes = await encoded.arrayBuffer();
    const response = await mock.handle(new URL(encoded.url), {
      method: "POST",
      body: bytes,
      headers: encoded.headers,
    });
    assert.equal(response?.status, 201);
    const saved = await response!.json();
    assert.equal(saved.original_filename, mockReceiptFile().name);
    assert.equal(saved.caption, "Delivery");
    assert.equal(saved.draft_revision, 2);
    const file = await request(
      mock,
      `/${DRAFT_ID}/attachments/${IMAGE_ATTACHMENT_ID}/file`,
    );
    assert.equal(file?.headers.get("Content-Type"), "image/png");
    assert.equal(
      (await file!.arrayBuffer()).byteLength,
      mockReceiptFile().size,
    );
    const post = {
      expected_revision: 2,
      posting_key: DRAFT_ID,
      attachment_ids: [IMAGE_ATTACHMENT_ID],
    };
    assert.equal(
      (await request(mock, `/${DRAFT_ID}/post`, "POST", post))?.status,
      200,
    );
    assert.equal(
      (await request(mock, `/${DRAFT_ID}/post`, "POST", post))?.status,
      200,
    );
    assert.equal(mock.posted.length, 1);
    const listed = await request(mock, "");
    assert.equal((await listed!.json()).total, 0);
    assert.equal(
      (
        await request(mock, `/${DRAFT_ID}/post`, "POST", {
          ...post,
          attachment_ids: [],
        })
      )?.status,
      409,
    );
  });

  it("fails a configured save once and accepts an identical retry", async () => {
    const mock = new WizardDraftMock({ failSave: 1 });
    const body = {
      draft_id: DRAFT_ID,
      wizard_state: makeWizardMockState({ attachments: [] }),
    };
    assert.equal((await request(mock, "", "POST", body))?.status, 503);
    assert.equal((await request(mock, "", "POST", body))?.status, 201);
  });

  it("uses deletion query fields and replays a removal after its response is lost", async () => {
    const mock = new WizardDraftMock();
    await create(mock);
    const form = new FormData();
    form.set("file", mockReceiptFile());
    form.set("attachment_id", IMAGE_ATTACHMENT_ID);
    form.set("expected_revision", "1");
    form.set("operation_id", "upload-1");
    await mock.handle(new URL(`${BASE}/${DRAFT_ID}/attachments`), {
      method: "POST",
      body: form,
    });
    const path = `/${DRAFT_ID}/attachments/${IMAGE_ATTACHMENT_ID}?expected_revision=2&operation_id=delete-1`;
    assert.equal((await request(mock, path, "DELETE"))?.status, 204);
    assert.equal((await request(mock, path, "DELETE"))?.status, 204);
    assert.equal((await request(mock, `/${DRAFT_ID}`))?.status, 200);
  });
});
