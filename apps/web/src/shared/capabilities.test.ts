import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { QueryClient, QueryObserver } from "@tanstack/react-query";
import type { CapabilityManifest } from "../lib/capabilities";
import {
  CAPABILITIES_VERSION_HEADER,
  observeCapabilitiesVersion,
  subscribeCapabilitiesVersion,
} from "../lib/capabilities-version";
import { capabilitiesKey, refetchStaleCapabilities } from "./capabilities";

/** Reports a version the way authenticatedRequest does for every API response. */
function reportVersion(version: string): void {
  observeCapabilitiesVersion(
    new Response(null, { headers: { [CAPABILITIES_VERSION_HEADER]: version } }),
  );
}

async function until(check: () => boolean): Promise<void> {
  for (let attempt = 0; attempt < 200 && !check(); attempt++) {
    await new Promise((resolve) => setTimeout(resolve, 5));
  }
}

function manifest(orgId: string, version: string): CapabilityManifest {
  return {
    org_id: orgId,
    version,
    modules: [],
    permissions: {},
    fields: {},
  };
}

describe("capabilitiesKey", () => {
  it("builds on the capabilities root and includes the organization", () => {
    assert.deepEqual(capabilitiesKey("org-1"), ["capabilities", "org-1"]);
    assert.notDeepEqual(capabilitiesKey("org-1"), capabilitiesKey("org-2"));
  });
});

describe("refetchStaleCapabilities", () => {
  it("refetches the manifest whose version differs from the reported one", () => {
    const client = new QueryClient();
    client.setQueryData(capabilitiesKey("org-1"), manifest("org-1", "c-1"));
    client.setQueryData(capabilitiesKey("org-2"), manifest("org-2", "c-9"));

    refetchStaleCapabilities(client, "c-2");

    assert.equal(
      client.getQueryState(capabilitiesKey("org-1"))?.isInvalidated,
      true,
    );
    assert.equal(
      client.getQueryState(capabilitiesKey("org-2"))?.isInvalidated,
      true,
    );
  });

  it("leaves a manifest alone when its version already matches", () => {
    const client = new QueryClient();
    client.setQueryData(capabilitiesKey("org-1"), manifest("org-1", "c-2"));

    refetchStaleCapabilities(client, "c-2");

    assert.equal(
      client.getQueryState(capabilitiesKey("org-1"))?.isInvalidated,
      false,
    );
  });

  it("does nothing when no manifest is cached", () => {
    const client = new QueryClient();
    refetchStaleCapabilities(client, "c-2");
    assert.equal(client.getQueryCache().getAll().length, 0);
  });
});

describe("version change through a live observer", () => {
  it("converges on the new manifest with a bounded number of fetches", async () => {
    const client = new QueryClient();
    const key = capabilitiesKey("org-live");
    let serverVersion = "c-1";
    let fetches = 0;
    const unsubscribe = subscribeCapabilitiesVersion((version) =>
      refetchStaleCapabilities(client, version),
    );
    const observer = new QueryObserver<CapabilityManifest>(client, {
      queryKey: key,
      queryFn: async () => {
        fetches += 1;
        const version = serverVersion;
        // authenticatedRequest reports the version before the body is parsed.
        reportVersion(version);
        return manifest("org-live", version);
      },
      staleTime: Number.POSITIVE_INFINITY,
      retry: false,
    });
    const stop = observer.subscribe(() => {});
    try {
      await until(() => client.getQueryData(key) !== undefined);
      assert.equal(
        client.getQueryData<CapabilityManifest>(key)?.version,
        "c-1",
      );

      serverVersion = "c-2";
      reportVersion("c-2"); // an unrelated API response reports the new version
      await until(
        () => client.getQueryData<CapabilityManifest>(key)?.version === "c-2",
      );
      await new Promise((resolve) => setTimeout(resolve, 50));

      assert.equal(
        client.getQueryData<CapabilityManifest>(key)?.version,
        "c-2",
      );
      assert.equal(fetches, 2, "one fetch at sign-in, one after the change");
    } finally {
      stop();
      unsubscribe();
      client.clear();
    }
  });
});
