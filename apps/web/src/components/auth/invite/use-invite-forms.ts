import { useEffect, useMemo, useRef, useState } from "react";
import { requestInvitePhoneCode } from "../../../lib/invite-acceptance";
import {
  type InviteSignInChannel,
  inviteAcceptSchema,
  inviteCreateDefaults,
  inviteCreateSchema,
  inviteSignInDefaults,
  inviteSignInSchema,
} from "../../../lib/invite-form";
import {
  PHONE_CODE_RESEND_SECONDS,
  phoneCodeFailureKey,
} from "../../../lib/invite-page";
import { useZodForm } from "../../../shared/forms";

/** The sign-in, sign-up, phone code, and accept state of the invite page. */
export function useInviteForms(channel: InviteSignInChannel = "email") {
  const isPhone = channel === "phone";
  const signInSchema = useMemo(() => inviteSignInSchema(channel), [channel]);
  const createSchema = useMemo(() => inviteCreateSchema(isPhone), [isPhone]);

  const signIn = useZodForm(signInSchema, {
    defaultValues: inviteSignInDefaults(),
    reValidateMode: "onSubmit",
  });
  const create = useZodForm(createSchema, {
    defaultValues: inviteCreateDefaults(),
    reValidateMode: "onSubmit",
  });
  const accept = useZodForm(inviteAcceptSchema, {
    defaultValues: {},
  });

  const [forceSignIn, setForceSignIn] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  // Set once an accepted invite hands off to the app, so the page does not
  // flash its own content while the router leaves.
  const [leaving, setLeaving] = useState(false);
  const [readyNotice, setReadyNotice] = useState(false);
  // Phone invitations: whether the one-time code was sent, and the seconds
  // left before another may be requested.
  const [codeSent, setCodeSent] = useState(false);
  const [sendingCode, setSendingCode] = useState(false);
  const [resendIn, setResendIn] = useState(0);
  const otpRef = useRef<HTMLInputElement>(null);

  // Typing clears validation and server errors without re-validating until submit.
  const { watch: watchSignIn, clearErrors: clearSignInErrors } = signIn.form;
  useEffect(() => {
    const subscription = watchSignIn((_values, info) => {
      if (info.type === "change") clearSignInErrors();
    });
    return () => subscription.unsubscribe();
  }, [watchSignIn, clearSignInErrors]);

  const { watch: watchCreate, clearErrors: clearCreateErrors } = create.form;
  useEffect(() => {
    const subscription = watchCreate((_values, info) => {
      if (info.type === "change") clearCreateErrors();
    });
    return () => subscription.unsubscribe();
  }, [watchCreate, clearCreateErrors]);

  // A session change (signed out) returns the person to the forms with the
  // token still held.
  const resetForms = () => {
    signIn.form.reset(inviteSignInDefaults());
    create.form.reset(inviteCreateDefaults());
    accept.form.reset({});
    setReadyNotice(false);
    setForceSignIn(false);
    setCodeSent(false);
    setResendIn(0);
  };

  // Counts the resend wait down one second at a time.
  useEffect(() => {
    if (resendIn <= 0) return;
    const timer = window.setTimeout(() => setResendIn((n) => n - 1), 1000);
    return () => window.clearTimeout(timer);
  }, [resendIn]);

  const sendPhoneCode = async (inviteToken: string) => {
    if (sendingCode || resendIn > 0) return;
    setSendingCode(true);
    create.form.clearErrors();
    const result = await requestInvitePhoneCode(inviteToken);
    setSendingCode(false);
    if (!result.ok) {
      create.form.setError("phoneCode", {
        type: "server",
        message: phoneCodeFailureKey(result.failure),
      });
      return;
    }
    setCodeSent(true);
    create.form.setValue("phoneCode", "");
    setResendIn(PHONE_CODE_RESEND_SECONDS);
  };

  // The code field mounts once the code is sent; focus it then.
  useEffect(() => {
    if (codeSent) otpRef.current?.focus();
  }, [codeSent]);

  return {
    signIn,
    create,
    accept,
    forceSignIn,
    setForceSignIn,
    submitting,
    setSubmitting,
    leaving,
    setLeaving,
    readyNotice,
    setReadyNotice,
    codeSent,
    sendingCode,
    resendIn,
    sendPhoneCode,
    otpRef,
    resetForms,
  };
}

export type InviteForms = ReturnType<typeof useInviteForms>;
