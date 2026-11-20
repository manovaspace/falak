import { describe, expect, it } from "vitest";
import {
  isSnoozed,
  parseSnooze,
  resolveUpdateAvailable,
} from "../src/use-app-version-update";

describe("resolveUpdateAvailable", () => {
  it("returns false if remote buildId matches local buildId", () => {
    expect(
      resolveUpdateAvailable({
        localBuildId: "build-123",
        localEnvironment: "production",
        remoteBuildId: "build-123",
      }),
    ).toBe(false);
  });

  it("returns false if local build is development local", () => {
    expect(
      resolveUpdateAvailable({
        localBuildId: "local",
        localEnvironment: "development",
        remoteBuildId: "build-456",
      }),
    ).toBe(false);
  });

  it("returns true if remote buildId differs from local buildId", () => {
    expect(
      resolveUpdateAvailable({
        localBuildId: "build-123",
        localEnvironment: "production",
        remoteBuildId: "build-456",
      }),
    ).toBe(true);
  });

  it("returns false if remote buildId is missing or unknown", () => {
    expect(
      resolveUpdateAvailable({
        localBuildId: "build-123",
        localEnvironment: "production",
        remoteBuildId: "",
      }),
    ).toBe(false);

    expect(
      resolveUpdateAvailable({
        localBuildId: "build-123",
        localEnvironment: "production",
        remoteBuildId: "unknown",
      }),
    ).toBe(false);
  });

  it("returns true in staging when remote differs", () => {
    expect(
      resolveUpdateAvailable({
        localBuildId: "staging-1",
        localEnvironment: "staging",
        remoteBuildId: "staging-2",
      }),
    ).toBe(true);
  });

  it("returns false when a reload to the remote build was already tried", () => {
    expect(
      resolveUpdateAvailable({
        localBuildId: "build-123",
        localEnvironment: "production",
        remoteBuildId: "build-456",
        reloadedForBuildId: "build-456",
      }),
    ).toBe(false);
  });

  it("returns true when the reload attempt was for a different build", () => {
    expect(
      resolveUpdateAvailable({
        localBuildId: "build-123",
        localEnvironment: "production",
        remoteBuildId: "build-789",
        reloadedForBuildId: "build-456",
      }),
    ).toBe(true);
  });

  it("returns true when reloadedForBuildId is null or absent", () => {
    expect(
      resolveUpdateAvailable({
        localBuildId: "build-123",
        localEnvironment: "production",
        remoteBuildId: "build-456",
        reloadedForBuildId: null,
      }),
    ).toBe(true);
    expect(
      resolveUpdateAvailable({
        localBuildId: "build-123",
        localEnvironment: "production",
        remoteBuildId: "build-456",
      }),
    ).toBe(true);
  });
});

describe("parseSnooze", () => {
  it("parses a valid snooze record", () => {
    expect(parseSnooze('{"buildId":"build-1","until":1700000000000}')).toEqual({
      buildId: "build-1",
      until: 1700000000000,
    });
  });

  it("returns null for null input", () => {
    expect(parseSnooze(null)).toBeNull();
  });

  it("returns null for empty input", () => {
    expect(parseSnooze("")).toBeNull();
  });

  it("returns null for garbage JSON without throwing", () => {
    expect(parseSnooze("{not json")).toBeNull();
    expect(parseSnooze("build-1")).toBeNull();
  });

  it("returns null for non-object JSON", () => {
    expect(parseSnooze("null")).toBeNull();
    expect(parseSnooze("42")).toBeNull();
    expect(parseSnooze('"build-1"')).toBeNull();
    expect(parseSnooze("[]")).toBeNull();
  });

  it("returns null when fields have wrong types", () => {
    expect(parseSnooze('{"buildId":1,"until":1700000000000}')).toBeNull();
    expect(parseSnooze('{"buildId":"build-1","until":"soon"}')).toBeNull();
    expect(parseSnooze('{"buildId":"build-1"}')).toBeNull();
    expect(parseSnooze('{"until":1700000000000}')).toBeNull();
  });
});

describe("isSnoozed", () => {
  const snooze = { buildId: "build-1", until: 2000 };

  it("returns true for the same build and not yet expired", () => {
    expect(isSnoozed(snooze, "build-1", 1000)).toBe(true);
  });

  it("returns false once expired", () => {
    expect(isSnoozed(snooze, "build-1", 2000)).toBe(false);
    expect(isSnoozed(snooze, "build-1", 3000)).toBe(false);
  });

  it("returns false for a different build id", () => {
    expect(isSnoozed(snooze, "build-2", 1000)).toBe(false);
  });

  it("returns false when there is no snooze or no build id", () => {
    expect(isSnoozed(null, "build-1", 1000)).toBe(false);
    expect(isSnoozed(snooze, null, 1000)).toBe(false);
    expect(isSnoozed(null, null, 1000)).toBe(false);
  });
});
