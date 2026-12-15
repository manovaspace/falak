import fs from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import {
  AppVersionToast,
  DEFAULT_TOAST_LABELS_EN,
  DEFAULT_TOAST_LABELS_FA,
  formatToastVersionLabel,
} from "../src/components/app-version-toast";
import * as RootExports from "../src/index";
import * as ReactExports from "../src/react/index";

describe("formatToastVersionLabel", () => {
  it("formats version for Persian locale", () => {
    const label = formatToastVersionLabel("1.2.0", "fa");
    expect(label).toContain("۱.۲.۰");
  });

  it("formats version for English locale", () => {
    const label = formatToastVersionLabel("1.2.0", "en");
    expect(label).toContain("1.2.0");
  });

  it("defaults to Persian locale when locale is omitted", () => {
    const label = formatToastVersionLabel("2.4.1");
    expect(label).toContain("۲.۴.۱");
  });

  it("handles empty or missing version string", () => {
    expect(formatToastVersionLabel("")).toBe("");
  });
});

describe("AppVersionToast exports", () => {
  it("exports AppVersionToast component and helper from components/app-version-toast", () => {
    expect(typeof AppVersionToast).toBe("function");
    expect(typeof formatToastVersionLabel).toBe("function");
  });

  it("exports AppVersionToast component from react entry", () => {
    expect(typeof ReactExports.AppVersionToast).toBe("function");
    expect(typeof ReactExports.formatToastVersionLabel).toBe("function");
  });

  it("exports AppVersionToast component from root entry", () => {
    expect(typeof RootExports.AppVersionToast).toBe("function");
    expect(typeof RootExports.formatToastVersionLabel).toBe("function");
  });
});

describe("AppVersionToast modal contract", () => {
  const source = fs.readFileSync(
    path.resolve(__dirname, "../src/components/app-version-toast.tsx"),
    "utf-8",
  );

  it("uses no mono font and keeps the version LTR inside bdi", () => {
    expect(source.includes("font-mono")).toBe(false);
    expect(source.includes('<bdi dir="ltr"')).toBe(true);
  });

  it("derives dialog dir and lang from locale", () => {
    expect(source.includes("dir={dir}")).toBe(true);
    expect(source.includes("lang={locale}")).toBe(true);
  });

  it("keeps touch targets at least 44px and uses kit AlertDialog with cancel before action", () => {
    expect(source.includes("min-h-11")).toBe(true);
    expect(source.includes("AlertDialog")).toBe(true);
    expect(source.includes("AlertDialogCancel")).toBe(true);
    expect(source.includes("AlertDialogAction")).toBe(true);
    expect(source.indexOf("<AlertDialogCancel")).toBeLessThan(
      source.indexOf("<AlertDialogAction"),
    );
  });

  it("ships the Persian and English copy", () => {
    expect(DEFAULT_TOAST_LABELS_FA).toEqual({
      updateAvailable: "نسخه‌ی جدید آماده است",
      description:
        "برای دیدن تازه‌ترین تغییرات، صفحه را دوباره بارگذاری کنید. کارهای ثبت‌نشده از بین می‌رود.",
      reloadNow: "بارگذاری مجدد",
      dismiss: "بعداً",
      versionLabel: "نسخه",
    });
    expect(DEFAULT_TOAST_LABELS_EN).toEqual({
      updateAvailable: "A new version is ready",
      description:
        "Reload to get the latest changes. Anything not saved will be lost.",
      reloadNow: "Reload now",
      dismiss: "Later",
      versionLabel: "Version",
    });
  });
});
