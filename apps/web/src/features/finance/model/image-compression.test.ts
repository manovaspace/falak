import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  compressReceiptFile,
  PNG_REENCODE_THRESHOLD_BYTES,
} from "./image-compression";

describe("compressReceiptFile", () => {
  it("leaves PDFs untouched", async () => {
    const pdf = new File(["%PDF-1.4"], "invoice.pdf", {
      type: "application/pdf",
    });
    const out = await compressReceiptFile(pdf);
    assert.equal(out, pdf);
  });

  it("leaves small PNGs (< 1 MiB) untouched", async () => {
    const smallPng = new File([new Uint8Array(1024)], "receipt.png", {
      type: "image/png",
    });
    assert.ok(smallPng.size < PNG_REENCODE_THRESHOLD_BYTES);
    const out = await compressReceiptFile(smallPng);
    assert.equal(out, smallPng);
  });

  it("returns original JPEG gracefully when createImageBitmap is unavailable", async () => {
    const jpg = new File([new Uint8Array(2048)], "photo.jpg", {
      type: "image/jpeg",
    });
    const out = await compressReceiptFile(jpg);
    assert.equal(out, jpg);
  });
});
