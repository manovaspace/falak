import { Badge, Button, FieldMessage } from "@manovaspace/ui";
import { useI18n } from "../../../lib/i18n";
import { failureText } from "../../../lib/login-failure";
import { LoadingSpinner } from "../../loading/LoadingSpinner";
import { DEMO_BUTTON, DEMO_ROLE_KEYS, ERROR_ID } from "./constants";
import type { LoginPageController } from "./useLoginPage";

/** Quick sign-in buttons for the demo roles the API offers. */
export function DemoSignIn({
  login,
  demoRoles,
}: {
  login: LoginPageController;
  demoRoles: string[];
}) {
  const { t } = useI18n();
  const { demoBusy, failure, startDemo } = login;
  const errorText = failure ? failureText(failure, t) : "";
  return (
    <section
      aria-labelledby="demo-login-heading"
      className="mt-2 flex w-full flex-col gap-2 border-t border-border pt-4"
    >
      <div className="flex items-center justify-between gap-2">
        <h2
          id="demo-login-heading"
          className="text-sm font-medium text-muted-foreground"
        >
          {t("demoFastLogin")}
        </h2>
        <Badge variant="secondary">{t("demoBadge")}</Badge>
      </div>
      <div className="flex flex-wrap gap-2">
        {demoRoles.map((role) => {
          const key = DEMO_ROLE_KEYS.get(role);
          return (
            <Button
              key={role}
              type="button"
              variant="outline"
              className={DEMO_BUTTON}
              disabled={demoBusy !== null}
              aria-busy={demoBusy === role || undefined}
              onClick={() => void startDemo(role)}
            >
              {demoBusy === role && (
                <LoadingSpinner size="sm" className="me-2" />
              )}
              {key ? t(key) : role}
            </Button>
          );
        })}
      </div>
      {failure && (
        <FieldMessage id={ERROR_ID} variant="error" role="alert">
          {errorText}
        </FieldMessage>
      )}
    </section>
  );
}
