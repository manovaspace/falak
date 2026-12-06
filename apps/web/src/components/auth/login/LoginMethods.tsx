import {
  Button,
  DevicePhoneMobileIcon,
  MailIcon,
  Skeleton,
  UserIcon,
} from "@manovaspace/ui";
import Link from "next/link";
import { useI18n } from "../../../lib/i18n";
import { LoadingSpinner } from "../../loading/LoadingSpinner";
import { GoogleMark } from "../GoogleMark";
import { METHOD_BUTTON } from "./constants";
import { DemoSignIn } from "./DemoSignIn";
import type { LoginPageActions, LoginPageController } from "./useLoginPage";

type LoginMethodsProps = {
  login: LoginPageController;
  onGoogle?: LoginPageActions["onGoogle"];
  googlePending: boolean;
  inviteHref: string;
  demoRoles: string[];
  onDemoLogin?: LoginPageActions["onDemoLogin"];
};

/** The sign-in method list: Google, mobile, account, invitation and demo roles. */
export function LoginMethods({
  login,
  onGoogle,
  googlePending,
  inviteHref,
  demoRoles,
  onDemoLogin,
}: LoginMethodsProps) {
  const { t } = useI18n();
  const { googleBusy, startGoogle, choose, methodButtonRefs } = login;
  return (
    <div className="flex w-full flex-col gap-3">
      {googlePending && !onGoogle && (
        <Skeleton className="h-12 w-full" aria-hidden="true" />
      )}
      {onGoogle && (
        <Button
          type="button"
          variant="outline"
          className={METHOD_BUTTON}
          disabled={googleBusy}
          aria-busy={googleBusy || undefined}
          onClick={() => void startGoogle()}
        >
          {googleBusy ? (
            <LoadingSpinner size="sm" className="size-5 shrink-0" />
          ) : (
            <GoogleMark className="size-5 shrink-0" />
          )}
          <span>{t("signInWithGoogle")}</span>
        </Button>
      )}
      <Button
        type="button"
        variant="outline"
        className={METHOD_BUTTON}
        ref={(element: HTMLButtonElement | null) => {
          methodButtonRefs.current.mobile = element;
        }}
        onClick={() => choose("mobile")}
      >
        <DevicePhoneMobileIcon aria-hidden="true" className="size-5 shrink-0" />
        <span>{t("signInWithMobile")}</span>
      </Button>
      <Button
        type="button"
        variant="outline"
        className={METHOD_BUTTON}
        ref={(element: HTMLButtonElement | null) => {
          methodButtonRefs.current.account = element;
        }}
        onClick={() => choose("account")}
      >
        <UserIcon aria-hidden="true" className="size-5 shrink-0" />
        <span>{t("signInWithAccount")}</span>
      </Button>
      <Button asChild variant="outline" className={METHOD_BUTTON}>
        <Link href={inviteHref}>
          <MailIcon aria-hidden="true" className="size-5 shrink-0" />
          <span>{t("haveInvitation")}</span>
        </Link>
      </Button>

      {onDemoLogin && demoRoles.length > 0 && (
        <DemoSignIn login={login} demoRoles={demoRoles} />
      )}
    </div>
  );
}
