import {
  type FormEvent,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { useFormState } from "react-hook-form";
import type { MessageKey } from "../../../lib/i18n";
import type { LoginResult } from "../../../lib/login-failure";
import {
  type LoginMethod,
  readLastLoginMethod,
  writeLastLoginMethod,
} from "../../../lib/login-method";
import { useZodForm } from "../../../shared/forms";
import { PASSWORD_ID } from "./constants";
import {
  failureMessageKey,
  LOGIN_FORM_DEFAULTS,
  LOGIN_FORM_FIELDS,
  loginFormSchema,
} from "./login-form";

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
  const activeMethod: LoginMethod = view === "methods" ? "account" : view;
  const schema = useMemo(() => loginFormSchema(activeMethod), [activeMethod]);
  const { form, submit: handleZodSubmit } = useZodForm(schema, {
    defaultValues: LOGIN_FORM_DEFAULTS,
    reValidateMode: "onSubmit",
  });
  const { errors } = useFormState({ control: form.control });
  const [submitting, setSubmitting] = useState(false);
  const [googleBusy, setGoogleBusy] = useState(false);
  const [googleError, setGoogleError] = useState<MessageKey | null>(null);
  const [demoBusy, setDemoBusy] = useState<string | null>(null);
  const noticeRef = useRef<HTMLParagraphElement>(null);
  const methodButtonRefs = useRef<
    Partial<Record<LoginMethod, HTMLButtonElement | null>>
  >({});
  const returnFocusRef = useRef<LoginMethod | null>(null);

  const hasErrors = Boolean(
    errors.root || errors.identifier || errors.password,
  );
  const hasErrorsRef = useRef(hasErrors);
  hasErrorsRef.current = hasErrors;

  useEffect(() => {
    const subscription = form.watch((_values, { type }) => {
      if (type === "change" && hasErrorsRef.current) form.clearErrors();
    });
    return () => subscription.unsubscribe();
  }, [form]);

  // Signing in unmounts this form while the password field still holds the
  // secret. Browsers read that as a successful sign-in and offer to save it on
  // the next form submit, such as an transaction. Empty the field as the form leaves.
  useLayoutEffect(() => {
    return () => {
      const passwordInput = document.getElementById(PASSWORD_ID);
      if (passwordInput instanceof HTMLInputElement) {
        passwordInput.value = "";
      }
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
      form.setFocus(LOGIN_FORM_FIELDS.identifier);
    }
  }, [view, form]);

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
    form.reset(LOGIN_FORM_DEFAULTS);
    setView(method);
  };

  const leaveForm = () => {
    if (view === "methods") return;
    returnFocusRef.current = view;
    form.reset(LOGIN_FORM_DEFAULTS);
    setView("methods");
  };

  const runSubmit = handleZodSubmit(
    async (values) => {
      if (view === "methods") return;
      const method = view;
      setSubmitting(true);
      form.clearErrors();
      const result = await onLogin(method, values.identifier, values.password);
      if (result === "ok") {
        // Stay busy: the route leaves this page once the session is in place.
        writeLastLoginMethod(method);
        return;
      }
      setSubmitting(false);
      const message = failureMessageKey(result);
      if (result === "invalid-phone" || result === "invalid-identifier") {
        form.setError(LOGIN_FORM_FIELDS.identifier, {
          type: "server",
          message,
        });
        form.setFocus(LOGIN_FORM_FIELDS.identifier);
      } else if (result === "invalid") {
        form.setError(LOGIN_FORM_FIELDS.identifier, {
          type: "server",
          message,
        });
        form.setError(LOGIN_FORM_FIELDS.password, {
          type: "server",
          message,
        });
        form.setFocus(LOGIN_FORM_FIELDS.password);
      }
      form.setError("root", { type: "server", message });
    },
    (validationErrors) => {
      const message =
        validationErrors.identifier?.message ??
        validationErrors.password?.message;
      if (message) {
        form.setError("root", { type: "validation", message });
      }
    },
  );

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (submitting || view === "methods") return;
    void runSubmit(event);
  };

  // A quick sign-in stays busy on success: the route leaves this page once the
  // session is in place. Its failure shows in the same slot as the form's.
  const startDemo = async (role: string) => {
    if (demoBusy !== null || !onDemoLogin) return;
    setDemoBusy(role);
    form.clearErrors();
    const result = await onDemoLogin(role);
    if (result === "ok") return;
    setDemoBusy(null);
    form.setError("root", {
      type: "server",
      message: failureMessageKey(result),
    });
  };

  return {
    view,
    form,
    identifierRefused: Boolean(errors.identifier),
    passwordRefused: Boolean(errors.password),
    submitting,
    googleBusy,
    demoBusy,
    noticeRef,
    methodButtonRefs,
    shownNotice,
    choose,
    leaveForm,
    submit,
    startGoogle,
    startDemo,
  };
}
