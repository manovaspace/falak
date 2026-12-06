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
  checkDisplayName,
  checkNewPassword,
  tokenFromInput,
} from "../../../lib/invite-acceptance";
import { PHONE_CODE_LENGTH } from "../../../lib/invite-page";
import { normalizeAccountIdentifier } from "../../../lib/login-method";
import { toE164IranMobile } from "../../../lib/phone";
import type { InviteEntry } from "./use-invite-entry";
import type { InviteForms } from "./use-invite-forms";

type Router = ReturnType<typeof useRouter>;

/**
 * The handlers of the invitation page. They read the flow state and write it
 * through the setters of the two state hooks, in the same order as before.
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
    identifier,
    password,
    name,
    submitting,
    setSubmitting,
    setFieldError,
    setLeaving,
    setPassword,
    setReadyNotice,
    setForceSignIn,
    setPhoneCode,
    identifierRef,
    passwordRef,
    nameRef,
    otpRef,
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
    setFieldError(null);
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
      setFieldError({ field: "form", key });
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
    event: FormEvent<HTMLFormElement>,
    kind: "phone" | "email",
    inviteToken: string,
  ) => {
    event.preventDefault();
    if (submitting) return;
    const typed = identifier;
    const normalized =
      kind === "phone"
        ? toE164IranMobile(typed)
        : normalizeAccountIdentifier(typed);
    if (!normalized) {
      setFieldError({
        field: "identifier",
        key: kind === "phone" ? "invalidPhone" : "invalidIdentifier",
      });
      identifierRef.current?.focus();
      return;
    }
    if (password.length === 0) {
      setFieldError({ field: "password", key: "invitePasswordRequired" });
      passwordRef.current?.focus();
      return;
    }
    setSubmitting(true);
    setFieldError(null);
    const result = await acceptInviteAs(normalized, password, inviteToken);
    if (result === "ok") {
      setLeaving(true);
      router.replace("/");
      return;
    }
    setSubmitting(false);
    if (result === "invalid") {
      setFieldError({ field: "password", key: "invalidLogin" });
      passwordRef.current?.focus();
      return;
    }
    if (result === "joined") {
      // The membership exists; only the second sign-in failed.
      setPassword("");
      setReadyNotice(true);
      return;
    }
    if (result === "no-org") {
      setFieldError({ field: "form", key: "loginNoOrganization" });
    } else if (result === "not-for-account") {
      setFieldError({ field: "form", key: "inviteWrongAccount" });
    } else {
      setFieldError({ field: "form", key: "loginUnavailable" });
    }
  };

  const createAccount = async (
    event: FormEvent<HTMLFormElement>,
    inviteToken: string,
    // The one-time code of a phone invitation; undefined for an email one.
    code: string | undefined,
  ) => {
    event.preventDefault();
    if (submitting) return;
    if (code !== undefined && code.length !== PHONE_CODE_LENGTH) {
      setFieldError({ field: "code", key: "inviteCodeRequired" });
      otpRef.current?.focus();
      return;
    }
    const nameProblem = checkDisplayName(name);
    if (nameProblem) {
      setFieldError({
        field: "name",
        key:
          nameProblem === "required"
            ? "inviteNameRequired"
            : "inviteNameTooLong",
      });
      nameRef.current?.focus();
      return;
    }
    const passwordProblem = checkNewPassword(password);
    if (passwordProblem) {
      setFieldError({
        field: "password",
        key:
          passwordProblem === "required"
            ? "invitePasswordRequired"
            : "invitePasswordShort",
      });
      passwordRef.current?.focus();
      return;
    }
    setSubmitting(true);
    setFieldError(null);
    const created = await acceptInviteWithSignup({
      token: inviteToken,
      displayName: name,
      password,
      phoneCode: code,
    });
    if (!created.ok) {
      setSubmitting(false);
      if (created.reason === "account-exists") {
        // An account already uses the invited contact: sign in instead.
        setForceSignIn(true);
        setPassword("");
        return;
      }
      if (
        created.reason === "code-required" ||
        created.reason === "code-invalid"
      ) {
        setFieldError({
          field: "code",
          key:
            created.reason === "code-required"
              ? "inviteCodeRequired"
              : "inviteCodeInvalid",
        });
        setPhoneCode("");
        otpRef.current?.focus();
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
      setFieldError({ field: "form", key });
      return;
    }
    if (!created.identifier) {
      // An older server does not name the sign-in identifier.
      setLeaving(true);
      router.replace("/login");
      return;
    }
    try {
      await signIn(created.identifier, password, created.orgId);
    } catch {
      // The account and the membership exist; only the sign-in failed.
      setSubmitting(false);
      setPassword("");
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
