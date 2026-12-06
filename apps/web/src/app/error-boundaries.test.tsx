import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { render } from "@testing-library/react";
import { renderToStaticMarkup } from "react-dom/server";
import { messages } from "../lib/i18n";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
} from "../test/render";
import OpsErrorBoundary from "./(ops)/error";
import GlobalError from "./global-error";

function GlobalErrorMain(props: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  const html = GlobalError(props);
  return html.props.children.props.children;
}

describe("Error boundaries", () => {
  afterEach(() => {
    cleanup();
  });

  describe("Ops error boundary ((ops)/error.tsx)", () => {
    it("renders a div alert landmark with retry and home recovery actions", () => {
      let resetCalls = 0;
      const err = Object.assign(new Error("boom"), { digest: "DIGEST-1" });
      renderWithProviders(
        <OpsErrorBoundary
          error={err}
          reset={() => {
            resetCalls += 1;
          }}
        />,
      );

      const alert = screen.getByRole("alert");
      assert.equal(alert.tagName, "DIV");
      assert.ok(screen.getByText(messages.fa.opsErrorTitle));
      assert.ok(screen.getByText("DIGEST-1"));

      fireEvent.click(screen.getByRole("button", { name: messages.fa.retry }));
      assert.equal(resetCalls, 1);
      assert.ok(screen.getByRole("button", { name: messages.fa.home }));
    });
  });

  describe("Global error boundary (global-error.tsx)", () => {
    it("renders html, body, and a main alert landmark", () => {
      const err = Object.assign(new Error("root boom"), { digest: "DIGEST-2" });
      const html = renderToStaticMarkup(
        <GlobalError error={err} reset={() => {}} />,
      );
      assert.match(html, /<html\b[^>]*lang="fa"[^>]*dir="rtl"/);
      assert.match(html, /<body\b/);
      assert.match(html, /<main\b[^>]*role="alert"/);
      assert.ok(html.includes("DIGEST-2"));
    });

    it("provides retry and home recovery actions", () => {
      let resetCalls = 0;
      render(
        <GlobalErrorMain
          error={new Error("root boom")}
          reset={() => {
            resetCalls += 1;
          }}
        />,
      );

      const alert = screen.getByRole("alert");
      assert.equal(alert.tagName, "MAIN");

      fireEvent.click(screen.getByRole("button", { name: "تلاش دوباره" }));
      assert.equal(resetCalls, 1);
      assert.ok(screen.getByRole("button", { name: "بازگشت به خانه" }));
    });
  });
});
