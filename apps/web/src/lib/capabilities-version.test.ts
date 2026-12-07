import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  CAPABILITIES_VERSION_HEADER,
  capabilityVersionChanged,
  observeCapabilitiesVersion,
  subscribeCapabilitiesVersion,
} from "./capabilities-version";

function responseWith(version: string | null): Response {
  const headers = new Headers();
  if (version !== null) headers.set(CAPABILITIES_VERSION_HEADER, version);
  return new Response(null, { headers });
}

describe("observeCapabilitiesVersion", () => {
  it("passes the reported version to every subscriber", () => {
    const seen: string[] = [];
    const unsubscribe = subscribeCapabilitiesVersion((version) =>
      seen.push(version),
    );
    observeCapabilitiesVersion(responseWith("c-2"));
    unsubscribe();
    observeCapabilitiesVersion(responseWith("c-3"));
    assert.deepEqual(seen, ["c-2"]);
  });

  it("ignores responses without the header", () => {
    const seen: string[] = [];
    const unsubscribe = subscribeCapabilitiesVersion((version) =>
      seen.push(version),
    );
    observeCapabilitiesVersion(responseWith(null));
    unsubscribe();
    assert.deepEqual(seen, []);
  });
});

describe("capabilityVersionChanged", () => {
  it("is true only when a cached version differs from the reported one", () => {
    assert.equal(capabilityVersionChanged("c-1", "c-2"), true);
    assert.equal(capabilityVersionChanged("c-1", "c-1"), false);
  });

  it("is false when nothing is cached yet", () => {
    assert.equal(capabilityVersionChanged(undefined, "c-1"), false);
  });
});
