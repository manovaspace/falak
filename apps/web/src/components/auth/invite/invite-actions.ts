import type { useRouter } from "next/navigation";
import type { FormEvent } from "react";
import {
  acceptInviteAs,
  authenticatedRequest,
  signIn,
  signOut,
  switchOrg,
} from "../../../lib/auth-client";
import type { MessageKey } from "../../../lib/i18n";
import {
  acceptInviteSignedIn,
  acceptInviteWithSignup,
  tokenFromInput,
} from "../../../lib/invite-acceptance";
import {
  type InviteCreateFields,
  type InviteSignInChannel,
  type InviteSignInFields,
  toInviteSignInIdentifier,
} from "../../../lib/invite-form";
import type { InviteEntry } from "./use-invite-entry";
import type { InviteForms } from "./use-invite-forms";

type Router = ReturnType<typeof useRouter>;

/**
 * The handlers of the invitation page. They read the flow state and write it
 * through the two state hooks and their react-hook-form instances.
 */
export function createInviteActions({
  router,
  entry,
  forms,
}: {
  router: Router;
  entry: InviteEntry;
  forms: InviteForms;
}) {
  const {
    invite,
    setInvite,
    setToken,
    code,
    setCode,
    setEntryError,
    codeRef,
    previewGeneration,
  } = entry;
  const {
    signIn: signInForm,
    create: createForm,
    accept: acceptForm,
    submitting,
    setSubmitting,
    setLeaving,
    setReadyNotice,
    setForceSignIn,
    resetForms,
  } = forms;

  const submitCode = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const next = tokenFromInput(code);
    if (!next) {
      setEntryError(true);
      codeRef.current?.focus();
      return;
    }
    setEntryError(false);
    // The typed value is cleared: the code now lives in state only.
    setCode("");
    resetForms();
    setToken(next);
  };

  const chooseAnotherCode = () => {
    // An answer still in flight for the old code must not land after the reset.
    previewGeneration.current += 1;
    setToken(null);
    setInvite({ kind: "idle" });
    resetForms();
  };

  const acceptAsSignedIn = async () => {
    if (submitting || invite.kind !== "ready") return;
    setSubmitting(true);
    acceptForm.form.clearErrors();
    const result = await acceptInviteSignedIn(
      invite.token,
      authenticatedRequest,
    );
    if (!result.ok) {
      setSubmitting(false);
      const key: MessageKey =
        result.reason === "not-for-account"
          ? "inviteWrongAccount"
          : result.reason === "workspace-full"
            ? "inviteWorkspaceFull"
            : "inviteAcceptFailed";
      acceptForm.form.setError("root", { type: "server", message: key });
      return;
    }
    setLeaving(true);
    // The membership exists now. If the organization switch fails, the app
    // reconciles the account's organizations on arrival.
    await switchOrg(result.orgId);
    router.replace("/");
  };

  const switchAccount = async () => {
    if (submitting) return;
    await signOut();
    resetForms();
  };

  const signInAsExisting = async (
    values: InviteSignInFields,
    kind: InviteSignInChannel,
    inviteToken: string,
  ) => {
    if (submitting) return;
    const normalized = toInviteSignInIdentifier(values.identifier, kind);
    if (!normalized) return;
    setSubmitting(true);
    signInForm.form.clearErrors();
    const result = await acceptInviteAs(
      normalized,
      values.password,
      inviteToken,
    );
    if (result === "ok") {
      setLeaving(true);
      router.replace("/");
      return;
    }
    setSubmitting(false);
    if (result === "invalid") {
      signInForm.form.setError("password", {
        type: "server",
        message: "invalidLogin" satisfies MessageKey,
      });
      signInForm.form.setFocus("password");
      return;
    }
    if (result === "joined") {
      // The membership exists; only the second sign-in failed.
      signInForm.form.setValue("password", "");
      setReadyNotice(true);
      return;
    }
    const key: MessageKey =
      result === "no-org"
        ? "loginNoOrganization"
        : result === "not-for-account"
          ? "inviteWrongAccount"
          : "loginUnavailable";
    signInForm.form.setError("root", { type: "server", message: key });
  };

  const createAccount = async (
    values: InviteCreateFields,
    inviteToken: string,
    isPhone: boolean,
  ) => {
    if (submitting) return;
    setSubmitting(true);
    createForm.form.clearErrors();
    const created = await acceptInviteWithSignup({
      token: inviteToken,
      displayName: values.name,
      password: values.password,
      phoneCode: isPhone ? values.phoneCode : undefined,
    });
    if (!created.ok) {
      setSubmitting(false);
      if (created.reason === "account-exists") {
        // An account already uses the invited contact: sign in instead.
        setForceSignIn(true);
        createForm.form.setValue("password", "");
        signInForm.form.setValue("password", "");
        return;
      }
      if (
        created.reason === "code-required" ||
        created.reason === "code-invalid"
      ) {
        createForm.form.setValue("phoneCode", "");
        createForm.form.setError("phoneCode", {
          type: "server",
          message: (created.reason === "code-required"
            ? "inviteCodeRequired"
            : "inviteCodeInvalid") satisfies MessageKey,
        });
        createForm.form.setFocus("phoneCode");
        return;
      }
      const key: MessageKey =
        created.reason === "sign-up-disabled"
          ? "inviteSignUpDisabled"
          : created.reason === "workspace-full"
            ? "inviteWorkspaceFull"
            : created.reason === "rate-limited"
              ? "inviteRateLimited"
              : created.reason === "invalid"
                ? "inviteInvalid"
                : "inviteAcceptFailed";
      createForm.form.setError("root", { type: "server", message: key });
      return;
    }
    if (!created.identifier) {
      // An older server does not name the sign-in identifier.
      setLeaving(true);
      router.replace("/login");
      return;
    }
    try {
      await signIn(created.identifier, values.password, created.orgId);
    } catch {
      // The account and the membership exist; only the sign-in failed.
      setSubmitting(false);
      createForm.form.setValue("password", "");
      setReadyNotice(true);
      return;
    }
    setLeaving(true);
    router.replace("/");
  };

  return {
    submitCode,
    chooseAnotherCode,
    acceptAsSignedIn,
    switchAccount,
    signInAsExisting,
    createAccount,
  };
}

export type InviteActions = ReturnType<typeof createInviteActions>;
