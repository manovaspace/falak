import {
  type FormEvent,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import type { MessageKey } from "../../../lib/i18n";
import type { Failure, LoginResult } from "../../../lib/login-failure";
import {
  type LoginMethod,
  readLastLoginMethod,
  writeLastLoginMethod,
} from "../../../lib/login-method";

export type View = "methods" | LoginMethod;

/** What the sign-in page hands its state hook: the page's callbacks and notice. */
export type LoginPageActions = {
  onLogin: (
    method: LoginMethod,
    identifier: string,
    password: string,
  ) => Promise<LoginResult>;
  onGoogle?: (() => Promise<MessageKey | null>) | null;
  notice?: MessageKey | null;
  onDemoLogin?: ((role: string) => Promise<LoginResult>) | null;
};

export type LoginPageController = ReturnType<typeof useLoginPage>;

/**
 * The sign-in page's form state, refs and handlers. The page calls it once, so
 * the state lives for the page's whole lifetime, across view changes.
 */
export function useLoginPage({
  onLogin,
  onGoogle,
  notice,
  onDemoLogin,
}: LoginPageActions) {
  // The method used last on this device opens its form directly; the method
  // list is one tap away.
  const [view, setView] = useState<View>(
    () => readLastLoginMethod() ?? "methods",
  );
  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [failure, setFailure] = useState<Failure | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [googleBusy, setGoogleBusy] = useState(false);
  const [googleError, setGoogleError] = useState<MessageKey | null>(null);
  const [demoBusy, setDemoBusy] = useState<string | null>(null);
  const noticeRef = useRef<HTMLParagraphElement>(null);
  const identifierRef = useRef<HTMLInputElement>(null);
  const passwordRef = useRef<HTMLInputElement>(null);
  const methodButtonRefs = useRef<
    Partial<Record<LoginMethod, HTMLButtonElement | null>>
  >({});
  const returnFocusRef = useRef<LoginMethod | null>(null);

  // Signing in unmounts this form while the password field still holds the
  // secret. Browsers read that as a successful sign-in and offer to save it on
  // the next form submit, such as an expense. Empty the field as the form leaves.
  useLayoutEffect(() => {
    return () => {
      if (passwordRef.current) passwordRef.current.value = "";
    };
  }, []);

  // Entering a form focuses its identifier on fine pointers only, so a phone
  // keyboard does not open by itself. Returning to the list focuses the button
  // of the method just left.
  useEffect(() => {
    if (view === "methods") {
      const method = returnFocusRef.current;
      returnFocusRef.current = null;
      if (method) methodButtonRefs.current[method]?.focus();
      return;
    }
    if (window.matchMedia("(pointer: fine)").matches) {
      identifierRef.current?.focus();
    }
  }, [view]);

  // The shown alert is the Google refusal of this click, or the one the page was
  // opened with. Focus moves to it so a screen reader announces the refusal.
  const shownNotice = googleError ?? notice;
  useEffect(() => {
    if (shownNotice) noticeRef.current?.focus();
  }, [shownNotice]);

  // Google leaves the app: the button stays busy until the browser navigates
  // away, and a refusal comes back as copy under the notice slot.
  const startGoogle = async () => {
    if (!onGoogle || googleBusy) return;
    setGoogleBusy(true);
    setGoogleError(null);
    const refusal = await onGoogle();
    if (refusal === null) return;
    setGoogleBusy(false);
    setGoogleError(refusal);
  };

  const choose = (method: LoginMethod) => {
    setIdentifier("");
    setPassword("");
    setFailure(null);
    setView(method);
  };

  const leaveForm = () => {
    if (view === "methods") return;
    returnFocusRef.current = view;
    setIdentifier("");
    setPassword("");
    setFailure(null);
    setView("methods");
  };

  const submit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (submitting || view === "methods") return;
    const method = view;
    setSubmitting(true);
    setFailure(null);
    const result = await onLogin(method, identifier, password);
    if (result === "ok") {
      // Stay busy: the route leaves this page once the session is in place.
      writeLastLoginMethod(method);
      return;
    }
    setSubmitting(false);
    setFailure(result);
    if (result === "invalid-phone" || result === "invalid-identifier") {
      identifierRef.current?.focus();
    } else if (result === "invalid") {
      passwordRef.current?.focus();
    }
  };

  // A quick sign-in stays busy on success: the route leaves this page once the
  // session is in place. Its failure shows in the same slot as the form's.
  const startDemo = async (role: string) => {
    if (demoBusy !== null || !onDemoLogin) return;
    setDemoBusy(role);
    setFailure(null);
    const result = await onDemoLogin(role);
    if (result === "ok") return;
    setDemoBusy(null);
    setFailure(result);
  };

  return {
    view,
    identifier,
    setIdentifier,
    password,
    setPassword,
    failure,
    setFailure,
    submitting,
    googleBusy,
    demoBusy,
    noticeRef,
    identifierRef,
    passwordRef,
    methodButtonRefs,
    shownNotice,
    choose,
    leaveForm,
    submit,
    startGoogle,
    startDemo,
  };
}
