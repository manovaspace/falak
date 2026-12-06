import { useEffect, useRef, useState } from "react";
import { requestInvitePhoneCode } from "../../../lib/invite-acceptance";
import {
  type FieldError,
  PHONE_CODE_RESEND_SECONDS,
  phoneCodeFailureKey,
} from "../../../lib/invite-page";

/** The sign-in, sign-up and phone code state of a signed-out person. */
export function useInviteForms() {
  // Sign-in or sign-up form state for a signed-out person.
  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [name, setName] = useState("");
  const [forceSignIn, setForceSignIn] = useState(false);
  const [fieldError, setFieldError] = useState<FieldError | null>(null);
  const [submitting, setSubmitting] = useState(false);
  // Set once an accepted invite hands off to the app, so the page does not
  // flash its own content while the router leaves.
  const [leaving, setLeaving] = useState(false);
  const [readyNotice, setReadyNotice] = useState(false);
  // Phone invitations: the one-time code, whether it was sent, and the seconds
  // left before another may be requested.
  const [phoneCode, setPhoneCode] = useState("");
  const [codeSent, setCodeSent] = useState(false);
  const [sendingCode, setSendingCode] = useState(false);
  const [resendIn, setResendIn] = useState(0);
  const otpRef = useRef<HTMLInputElement>(null);
  const identifierRef = useRef<HTMLInputElement>(null);
  const nameRef = useRef<HTMLInputElement>(null);
  const passwordRef = useRef<HTMLInputElement>(null);

  // A session change (signed out) returns the person to the forms with the
  // token still held.
  const resetForms = () => {
    setIdentifier("");
    setPassword("");
    setName("");
    setFieldError(null);
    setReadyNotice(false);
    setForceSignIn(false);
    setPhoneCode("");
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
    setFieldError(null);
    const result = await requestInvitePhoneCode(inviteToken);
    setSendingCode(false);
    if (!result.ok) {
      setFieldError({
        field: "code",
        key: phoneCodeFailureKey(result.failure),
      });
      return;
    }
    setCodeSent(true);
    setPhoneCode("");
    setResendIn(PHONE_CODE_RESEND_SECONDS);
  };

  // The code field mounts once the code is sent; focus it then.
  useEffect(() => {
    if (codeSent) otpRef.current?.focus();
  }, [codeSent]);

  return {
    identifier,
    setIdentifier,
    password,
    setPassword,
    name,
    setName,
    forceSignIn,
    setForceSignIn,
    fieldError,
    setFieldError,
    submitting,
    setSubmitting,
    leaving,
    setLeaving,
    readyNotice,
    setReadyNotice,
    phoneCode,
    setPhoneCode,
    codeSent,
    sendingCode,
    resendIn,
    sendPhoneCode,
    otpRef,
    identifierRef,
    nameRef,
    passwordRef,
    resetForms,
  };
}

export type InviteForms = ReturnType<typeof useInviteForms>;
