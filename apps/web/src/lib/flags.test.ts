import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  isLocalEnvironment,
  isVercelEnvironment,
  resolveFeatureFlags,
} from "./flags";

describe("Feature Flags & Environment Detection", () => {
  it("detects local environment correctly", () => {
    assert.equal(isLocalEnvironment({ NODE_ENV: "development" }, ""), true);
    assert.equal(
      isLocalEnvironment({ NODE_ENV: "production" }, "localhost"),
      true,
    );
    assert.equal(
      isLocalEnvironment({ NODE_ENV: "production" }, "127.0.0.1"),
      true,
    );
    assert.equal(
      isLocalEnvironment({ NODE_ENV: "production" }, "192.168.1.50"),
      true,
    );
    assert.equal(
      isLocalEnvironment({ NODE_ENV: "production" }, "ops.fryto.com"),
      false,
    );
  });

  it("detects Vercel deployment correctly", () => {
    assert.equal(
      isVercelEnvironment({ NEXT_PUBLIC_IS_VERCEL: "true" }, ""),
      true,
    );
    assert.equal(isVercelEnvironment({ VERCEL: "1" }, ""), true);
    assert.equal(
      isVercelEnvironment({ NODE_ENV: "production" }, "fryto-ops.vercel.app"),
      true,
    );
    assert.equal(
      isVercelEnvironment(
        { NODE_ENV: "production" },
        "fryto-xyz-alirezaopmc.vercel.app",
      ),
      true,
    );
    assert.equal(
      isVercelEnvironment(
        { NODE_ENV: "production" },
        "fryto-ops.demo.manova.space",
      ),
      true,
    );
    assert.equal(
      isVercelEnvironment({ NODE_ENV: "production" }, "ops.fryto.com"),
      false,
    );
  });

  it("enables quickLogin on Vercel even when NODE_ENV is production", () => {
    const flags = resolveFeatureFlags({
      env: { NODE_ENV: "production", NEXT_PUBLIC_IS_VERCEL: "true" },
      hostname: "fryto-ops.vercel.app",
    });
    assert.equal(flags.quickLogin, true);
  });

  it("disables quickLogin on strict production custom domain", () => {
    const flags = resolveFeatureFlags({
      env: { NODE_ENV: "production" },
      hostname: "ops.fryto.com",
    });
    assert.equal(flags.quickLogin, false);
  });

  it("respects explicit environment variable overrides", () => {
    const forcedOff = resolveFeatureFlags({
      env: {
        NODE_ENV: "development",
        NEXT_PUBLIC_ENABLE_QUICK_LOGIN: "false",
      },
      hostname: "localhost",
    });
    assert.equal(forcedOff.quickLogin, false);

    const forcedOn = resolveFeatureFlags({
      env: {
        NODE_ENV: "production",
        NEXT_PUBLIC_ENABLE_QUICK_LOGIN: "true",
      },
      hostname: "ops.fryto.com",
    });
    assert.equal(forcedOn.quickLogin, true);
  });

  it("respects runtime URL search parameter overrides", () => {
    const queryForcedOn = resolveFeatureFlags({
      env: { NODE_ENV: "production" },
      hostname: "ops.fryto.com",
      search: "?quick_login=1",
    });
    assert.equal(queryForcedOn.quickLogin, true);

    const queryForcedOff = resolveFeatureFlags({
      env: { NODE_ENV: "production", NEXT_PUBLIC_IS_VERCEL: "true" },
      hostname: "fryto-ops.vercel.app",
      search: "?quick_login=0",
    });
    assert.equal(queryForcedOff.quickLogin, false);
  });
});
