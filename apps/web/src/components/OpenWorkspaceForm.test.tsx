import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../lib/i18n";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
} from "../test/render";
import { OpenWorkspaceForm, workspaceSlugFromInput } from "./OpenWorkspaceForm";

const SUFFIX = ".falak.manova.space";

describe("workspace slug from input", () => {
  it("accepts a bare slug", () => {
    assert.equal(workspaceSlugFromInput("fryto", SUFFIX), "fryto");
  });

  it("accepts a full host ending with the suffix", () => {
    assert.equal(
      workspaceSlugFromInput("fryto.falak.manova.space", SUFFIX),
      "fryto",
    );
  });

  it("keeps the port of a suffix that carries one", () => {
    assert.equal(
      workspaceSlugFromInput(
        "fryto.falak.demo.manova.space:8443",
        ".falak.demo.manova.space:8443",
      ),
      "fryto",
    );
  });

  it("accepts a pasted URL of the tenant host", () => {
    for (const raw of [
      "https://fryto.falak.manova.space/",
      "https://fryto.falak.manova.space/login?next=%2F",
      "http://fryto.falak.manova.space#top",
    ]) {
      assert.equal(workspaceSlugFromInput(raw, SUFFIX), "fryto", raw);
    }
  });

  it("ignores case and surrounding spaces", () => {
    assert.equal(
      workspaceSlugFromInput("  Acme-Cafe.FALAK.manova.space ", SUFFIX),
      "acme-cafe",
    );
  });

  it("refuses an empty value and a value with inner spaces", () => {
    assert.equal(workspaceSlugFromInput("", SUFFIX), null);
    assert.equal(workspaceSlugFromInput("   ", SUFFIX), null);
    assert.equal(workspaceSlugFromInput("fry to", SUFFIX), null);
  });

  it("refuses a reserved label", () => {
    assert.equal(workspaceSlugFromInput("auth", SUFFIX), null);
    assert.equal(
      workspaceSlugFromInput("www.falak.manova.space", SUFFIX),
      null,
    );
    assert.equal(workspaceSlugFromInput("console", SUFFIX), null);
  });

  it("refuses invalid characters", () => {
    for (const raw of [
      "fry_to",
      "fryto!",
      "fryto.x",
      "1abc",
      "-abc",
      "ab--cd",
    ]) {
      assert.equal(workspaceSlugFromInput(raw, SUFFIX), null, raw);
    }
  });

  it("refuses a host with a wrong suffix", () => {
    assert.equal(
      workspaceSlugFromInput("fryto.falak.demo.manova.space", SUFFIX),
      null,
    );
    assert.equal(workspaceSlugFromInput("fryto.example.com", SUFFIX), null);
  });
});

describe("open workspace form", () => {
  afterEach(() => cleanup());

  it("renders one labelled LTR input named workspace", () => {
    renderWithProviders(<OpenWorkspaceForm suffix={SUFFIX} />);
    const input = screen.getByRole("textbox", {
      name: messages.fa.workspaceAddressLabel,
    });
    assert.equal(input.getAttribute("name"), "workspace");
    assert.equal(input.getAttribute("dir"), "ltr");
    assert.equal(input.getAttribute("inputmode"), "url");
    assert.equal(input.getAttribute("autocapitalize"), "none");
  });

  it("shows the suffix as LTR text next to the input", () => {
    renderWithProviders(<OpenWorkspaceForm suffix={SUFFIX} />);
    const suffixEl = screen.getByText(SUFFIX);
    assert.equal(suffixEl.getAttribute("dir"), "ltr");
  });

  it("renders the full-width submit button", () => {
    renderWithProviders(<OpenWorkspaceForm suffix={SUFFIX} />);
    const button = screen.getByRole("button", {
      name: messages.fa.workspaceOpenButton,
    });
    assert.equal(button.getAttribute("type"), "submit");
  });

  it("renders no alert before submit, shows an alert on invalid submit and clears it on input", () => {
    renderWithProviders(<OpenWorkspaceForm suffix={SUFFIX} />);
    assert.equal(screen.queryByRole("alert"), null);

    const input = screen.getByRole("textbox", {
      name: messages.fa.workspaceAddressLabel,
    });
    fireEvent.change(input, { target: { value: "bad_slug" } });
    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.workspaceOpenButton }),
    );

    const alert = screen.getByRole("alert");
    assert.ok(alert.textContent?.includes(messages.fa.workspaceAddressInvalid));

    fireEvent.change(input, { target: { value: "fryto" } });
    assert.equal(screen.queryByRole("alert"), null);
  });
});
