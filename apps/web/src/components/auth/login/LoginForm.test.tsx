import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { waitFor } from "@testing-library/react";
import { createElement } from "react";
import { messages } from "../../../lib/i18n";
import type { LoginResult } from "../../../lib/login-failure";
import { LOGIN_METHOD_STORAGE_KEY } from "../../../lib/login-method";
import {
  cleanup,
  fireEvent,
  renderWithRouter,
  screen,
} from "../../../test/render";
import { LoginPage } from "../../LoginPage";

function resetStorage() {
  localStorage.removeItem(LOGIN_METHOD_STORAGE_KEY);
}

describe("LoginPage form and quick sign-in behaviour", () => {
  afterEach(() => {
    cleanup();
    resetStorage();
  });

  it("renders stable field ids and validates mobile + password on submit", async () => {
    let calls = 0;
    renderWithRouter(
      createElement(LoginPage, {
        onLogin: async (): Promise<LoginResult> => {
          calls++;
          return "ok";
        },
      }),
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.signInWithMobile }),
    );

    const identifier = document.getElementById(
      "login-identifier",
    ) as HTMLInputElement;
    const password = document.getElementById(
      "login-password",
    ) as HTMLInputElement;
    assert.ok(identifier);
    assert.ok(password);

    fireEvent.click(screen.getByRole("button", { name: messages.fa.signIn }));

    await waitFor(() => {
      const alert = screen.getByRole("alert");
      assert.equal(alert.id, "login-error");
      assert.equal(alert.textContent, messages.fa.invalidPhone);
    });
    assert.equal(calls, 0);
    assert.equal(identifier.getAttribute("aria-invalid"), "true");
    assert.equal(identifier.getAttribute("aria-describedby"), "login-error");
    assert.equal(document.activeElement?.id, "login-identifier");

    fireEvent.change(identifier, { target: { value: "09121234567" } });
    await waitFor(() => {
      assert.equal(screen.queryByRole("alert"), null);
    });

    fireEvent.click(screen.getByRole("button", { name: messages.fa.signIn }));
    await waitFor(() => {
      const alert = screen.getByRole("alert");
      assert.equal(alert.textContent, messages.fa.invitePasswordRequired);
    });
    assert.equal(calls, 0);
    assert.equal(password.getAttribute("aria-describedby"), "login-error");
    assert.equal(document.activeElement?.id, "login-password");
  });

  it("validates account identifier and passes credentials on valid submit", async () => {
    const received: Array<[string, string, string]> = [];
    renderWithRouter(
      createElement(LoginPage, {
        onLogin: async (method, identifier, password): Promise<LoginResult> => {
          received.push([method, identifier, password]);
          return "ok";
        },
      }),
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.signInWithAccount }),
    );

    const identifier = document.getElementById(
      "login-identifier",
    ) as HTMLInputElement;
    const password = document.getElementById(
      "login-password",
    ) as HTMLInputElement;

    fireEvent.change(identifier, { target: { value: "ali reza" } });
    fireEvent.click(screen.getByRole("button", { name: messages.fa.signIn }));
    await waitFor(() => {
      assert.equal(
        screen.getByRole("alert").textContent,
        messages.fa.invalidIdentifier,
      );
    });
    assert.equal(document.activeElement?.id, "login-identifier");

    fireEvent.change(identifier, { target: { value: "ali@example.com" } });
    fireEvent.change(password, { target: { value: "secret123" } });
    fireEvent.click(screen.getByRole("button", { name: messages.fa.signIn }));

    await waitFor(() => {
      assert.deepEqual(received, [["account", "ali@example.com", "secret123"]]);
    });
    assert.equal(localStorage.getItem(LOGIN_METHOD_STORAGE_KEY), "account");
  });

  it("marks refused credentials and focuses the rejected field on server failure", async () => {
    let nextResult: LoginResult = "invalid";
    renderWithRouter(
      createElement(LoginPage, {
        onLogin: async () => nextResult,
      }),
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.signInWithMobile }),
    );

    const identifier = document.getElementById(
      "login-identifier",
    ) as HTMLInputElement;
    const password = document.getElementById(
      "login-password",
    ) as HTMLInputElement;

    fireEvent.change(identifier, { target: { value: "09121234567" } });
    fireEvent.change(password, { target: { value: "wrongpass" } });
    fireEvent.click(screen.getByRole("button", { name: messages.fa.signIn }));

    await waitFor(() => {
      assert.equal(
        screen.getByRole("alert").textContent,
        messages.fa.invalidLogin,
      );
    });
    assert.equal(identifier.getAttribute("aria-describedby"), "login-error");
    assert.equal(password.getAttribute("aria-describedby"), "login-error");
    assert.equal(document.activeElement?.id, "login-password");

    nextResult = "invalid-phone";
    fireEvent.click(screen.getByRole("button", { name: messages.fa.signIn }));

    await waitFor(() => {
      assert.equal(
        screen.getByRole("alert").textContent,
        messages.fa.invalidPhone,
      );
    });
    assert.equal(document.activeElement?.id, "login-identifier");
  });

  it("clears the DOM password input on unmount and restores focus on leaveForm", async () => {
    const { unmount } = renderWithRouter(
      createElement(LoginPage, {
        onLogin: async (): Promise<LoginResult> => "ok",
      }),
    );

    const mobileButton = screen.getByRole("button", {
      name: messages.fa.signInWithMobile,
    });
    fireEvent.click(mobileButton);

    const password = document.getElementById(
      "login-password",
    ) as HTMLInputElement;
    fireEvent.change(password, { target: { value: "secret123" } });
    assert.equal(password.value, "secret123");

    unmount();
    assert.equal(password.value, "");
  });

  it("returns focus to the method button when leaving the form", async () => {
    renderWithRouter(
      createElement(LoginPage, {
        onLogin: async (): Promise<LoginResult> => "ok",
      }),
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.signInWithAccount }),
    );
    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.otherSignInWays }),
    );

    await waitFor(() => {
      const accountButton = screen.getByRole("button", {
        name: messages.fa.signInWithAccount,
      });
      assert.ok(document.activeElement === accountButton);
    });
  });

  it("focuses identifier on fine pointers only and opens directly on the remembered method", async () => {
    const originalMatchMedia = window.matchMedia;
    localStorage.setItem(LOGIN_METHOD_STORAGE_KEY, "mobile");
    window.matchMedia = ((query: string) =>
      ({
        matches: query === "(pointer: fine)",
        media: query,
        onchange: null,
        addListener: () => {},
        removeListener: () => {},
        addEventListener: () => {},
        removeEventListener: () => {},
        dispatchEvent: () => false,
      }) as MediaQueryList) as typeof window.matchMedia;

    try {
      renderWithRouter(
        createElement(LoginPage, {
          onLogin: async (): Promise<LoginResult> => "ok",
        }),
      );
      const identifier = document.getElementById("login-identifier");
      assert.ok(identifier);
      await waitFor(() => {
        assert.equal(document.activeElement?.id, "login-identifier");
      });
    } finally {
      window.matchMedia = originalMatchMedia;
    }
  });

  it("shows a failed quick sign-in through the form root error", async () => {
    renderWithRouter(
      createElement(LoginPage, {
        onLogin: async (): Promise<LoginResult> => "ok",
        demoRoles: ["owner"],
        onDemoLogin: async (): Promise<LoginResult> => "unavailable",
      }),
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.demoRoleOwner }),
    );

    await waitFor(() => {
      const alert = screen.getByRole("alert");
      assert.equal(alert.id, "login-error");
      assert.equal(alert.textContent, messages.fa.loginUnavailable);
    });
  });
});
