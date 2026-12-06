import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { waitFor } from "@testing-library/react";
import { messages } from "../lib/i18n";
import type { LoginResult } from "../lib/login-failure";
import { LOGIN_METHOD_STORAGE_KEY } from "../lib/login-method";
import {
  cleanup,
  fireEvent,
  renderWithRouter,
  screen,
  within,
} from "../test/render";
import DefaultLoginPage, { LoginPage, type LoginPageProps } from "./LoginPage";

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((r) => {
    resolve = r;
  });
  return { promise, resolve };
}

describe("LoginPage", () => {
  afterEach(() => {
    cleanup();
    localStorage.removeItem(LOGIN_METHOD_STORAGE_KEY);
  });

  it("renders both named and default exports on AuthShell with platform or tenant title", () => {
    renderWithRouter(
      <DefaultLoginPage onLogin={async (): Promise<LoginResult> => "ok"} />,
    );

    const heading = screen.getByRole("heading", {
      level: 1,
      name: messages.fa.loginTitle,
    });
    assert.ok(heading);
    const main = screen.getByRole("main");
    assert.ok(main.contains(heading));

    cleanup();

    const props: LoginPageProps = {
      onLogin: async () => "ok",
      tenant: { name: "فرایتو", logoUrl: null },
      inviteHref: "/custom-invite",
    };
    renderWithRouter(<LoginPage {...props} />);

    assert.ok(
      screen.getByRole("heading", {
        level: 1,
        name: messages.fa.loginTitleTenant.replace("{name}", "فرایتو"),
      }),
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.haveInvitation })
        .getAttribute("href"),
      "/custom-invite",
    );
  });

  it("renders the decorative orbit motif SVG outside the accessibility tree", () => {
    renderWithRouter(
      <LoginPage onLogin={async (): Promise<LoginResult> => "ok"} />,
    );

    const main = screen.getByRole("main");
    const motif = main.querySelector('svg[viewBox="0 0 400 400"]');
    assert.ok(motif);
    assert.equal(motif.getAttribute("aria-hidden"), "true");
    assert.equal(motif.getAttribute("focusable"), "false");
    assert.ok(motif.classList.contains("pointer-events-none"));
  });

  it("renders Google button only when onGoogle is given, marks busy while pending, and focuses refusal alert", async () => {
    renderWithRouter(
      <LoginPage onLogin={async (): Promise<LoginResult> => "ok"} />,
    );
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.signInWithGoogle }),
      null,
    );

    cleanup();

    const pendingGoogle = deferred<"loginUnavailable" | null>();
    renderWithRouter(
      <LoginPage
        onLogin={async (): Promise<LoginResult> => "ok"}
        onGoogle={() => pendingGoogle.promise}
      />,
    );

    const googleButton = screen.getByRole("button", {
      name: messages.fa.signInWithGoogle,
    });
    fireEvent.click(googleButton);

    assert.equal(googleButton.getAttribute("aria-busy"), "true");
    assert.equal((googleButton as HTMLButtonElement).disabled, true);

    pendingGoogle.resolve("loginUnavailable");

    await waitFor(() => {
      const alert = screen.getByRole("alert");
      assert.equal(alert.textContent, messages.fa.loginUnavailable);
      assert.ok(document.activeElement === alert);
    });
    assert.equal(googleButton.getAttribute("aria-busy"), null);
    assert.equal((googleButton as HTMLButtonElement).disabled, false);
  });

  it("holds the Google button place with a skeleton while availability loads and focuses initial notice", () => {
    const { container } = renderWithRouter(
      <LoginPage
        onLogin={async (): Promise<LoginResult> => "ok"}
        googlePending
        onGoogle={null}
        notice="loginNoOrganization"
      />,
    );

    assert.equal(
      screen.queryByRole("button", { name: messages.fa.signInWithGoogle }),
      null,
    );
    assert.ok(container.querySelector('[data-slot="skeleton"]'));

    const alert = screen.getByRole("alert");
    assert.equal(alert.textContent, messages.fa.loginNoOrganization);
    assert.ok(document.activeElement === alert);
  });

  it("links to /privacy in the footer and switches between fa and en locales", () => {
    renderWithRouter(
      <LoginPage onLogin={async (): Promise<LoginResult> => "ok"} />,
    );

    const privacyLink = screen.getByRole("link", {
      name: messages.fa.privacyPolicy,
    });
    assert.equal(privacyLink.getAttribute("href"), "/privacy");

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.languageEnglish }),
    );
    assert.ok(
      screen.getByRole("heading", {
        level: 1,
        name: messages.en.loginTitle,
      }),
    );
    assert.ok(
      screen.getByRole("button", { name: messages.en.languagePersian }),
    );
  });

  it("configures mobile MsisdnInput, account text input, LTR password toggle, and busy submit state", async () => {
    const pendingLogin = deferred<LoginResult>();
    renderWithRouter(<LoginPage onLogin={() => pendingLogin.promise} />);

    // Methods view shows mobile, account, and default /invite link
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.haveInvitation })
        .getAttribute("href"),
      "/invite",
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.signInWithMobile }),
    );

    const mobileInput = screen.getByRole("textbox", {
      name: messages.fa.phone,
    });
    assert.equal(mobileInput.getAttribute("autocomplete"), "username");

    const submitButton = screen.getByRole("button", {
      name: messages.fa.signIn,
    }) as HTMLButtonElement;
    assert.equal(submitButton.disabled, false);

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.otherSignInWays }),
    );
    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.signInWithAccount }),
    );

    const accountInput = screen.getByRole("textbox", {
      name: messages.fa.accountIdentifierLabel,
    });
    assert.equal(accountInput.getAttribute("type"), "text");
    assert.equal(accountInput.getAttribute("autocomplete"), "username");
    assert.equal(accountInput.getAttribute("autocapitalize"), "none");
    assert.equal(accountInput.getAttribute("autocorrect"), "off");
    assert.equal(accountInput.getAttribute("spellcheck"), "false");

    const passwordInput = document.getElementById(
      "login-password",
    ) as HTMLInputElement;
    assert.ok(passwordInput);
    assert.equal(passwordInput.getAttribute("type"), "password");
    assert.equal(passwordInput.getAttribute("dir"), "ltr");
    assert.equal(
      passwordInput.getAttribute("autocomplete"),
      "current-password",
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.showPassword }),
    );
    assert.equal(passwordInput.getAttribute("type"), "text");
    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.hidePassword }),
    );
    assert.equal(passwordInput.getAttribute("type"), "password");

    const accountSubmit = screen.getByRole("button", {
      name: messages.fa.signIn,
    }) as HTMLButtonElement;
    assert.equal(accountSubmit.disabled, false);

    fireEvent.change(accountInput, { target: { value: "ali@example.com" } });
    fireEvent.change(passwordInput, { target: { value: "secret123" } });
    fireEvent.click(accountSubmit);

    await waitFor(() => {
      assert.equal(accountSubmit.disabled, true);
      assert.equal(accountSubmit.getAttribute("aria-busy"), "true");
    });

    pendingLogin.resolve("invalid");
    await waitFor(() => {
      assert.equal(
        screen.getByRole("alert").textContent,
        messages.fa.invalidLogin,
      );
    });
    assert.equal(localStorage.getItem(LOGIN_METHOD_STORAGE_KEY), null);
  });

  it("renders demo quick sign-in only with demoRoles and onDemoLogin, disables all roles while in flight, and omits password", async () => {
    renderWithRouter(
      <LoginPage
        onLogin={async (): Promise<LoginResult> => "ok"}
        demoRoles={["owner"]}
        onDemoLogin={null}
      />,
    );
    assert.equal(
      screen.queryByRole("heading", { name: messages.fa.demoFastLogin }),
      null,
    );

    cleanup();

    const pendingDemo = deferred<LoginResult>();
    const calls: string[] = [];
    renderWithRouter(
      <LoginPage
        onLogin={async (): Promise<LoginResult> => "ok"}
        demoRoles={["owner", "admin", "supervisor", "staff", "custom-role"]}
        onDemoLogin={async (role) => {
          calls.push(role);
          return pendingDemo.promise;
        }}
      />,
    );

    const demoHeading = screen.getByRole("heading", {
      name: messages.fa.demoFastLogin,
    });
    const section = demoHeading.closest("section");
    assert.ok(section);
    assert.ok(within(section).getByText(messages.fa.demoBadge));
    assert.equal(document.getElementById("login-password"), null);

    const ownerButton = within(section).getByRole("button", {
      name: messages.fa.demoRoleOwner,
    }) as HTMLButtonElement;
    const adminButton = within(section).getByRole("button", {
      name: messages.fa.demoRoleAdmin,
    }) as HTMLButtonElement;
    const supervisorButton = within(section).getByRole("button", {
      name: messages.fa.demoRoleSupervisor,
    }) as HTMLButtonElement;
    const staffButton = within(section).getByRole("button", {
      name: messages.fa.demoRoleStaff,
    }) as HTMLButtonElement;
    const customButton = within(section).getByRole("button", {
      name: "custom-role",
    }) as HTMLButtonElement;

    fireEvent.click(ownerButton);

    assert.equal(ownerButton.disabled, true);
    assert.equal(ownerButton.getAttribute("aria-busy"), "true");
    assert.equal(adminButton.disabled, true);
    assert.equal(adminButton.getAttribute("aria-busy"), null);
    assert.equal(supervisorButton.disabled, true);
    assert.equal(staffButton.disabled, true);
    assert.equal(customButton.disabled, true);

    fireEvent.click(adminButton);
    assert.deepEqual(calls, ["owner"]);

    pendingDemo.resolve("ok");
    await Promise.resolve();
  });
});
