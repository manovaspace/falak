"use client";

import {
  Avatar,
  AvatarFallback,
  Button,
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@manovaspace/ui";
import { useRouter } from "next/navigation";
import Icon from "../components/Icon";
import { useSessionRoles } from "../lib/auth";
import { hasDisplayName } from "../lib/display-name";
import { useI18n } from "../lib/i18n";
import { sessionRoleLabels } from "../lib/members/access";
import type { User } from "../lib/store";

export default function ShellUserMenu({
  user,
  onLogout,
}: {
  user: User;
  onLogout?: () => void;
}) {
  const router = useRouter();
  const { locale, t } = useI18n();
  const sessionRoles = useSessionRoles();
  const initial = user.name[locale].trim().charAt(0);
  const named = hasDisplayName(user.name);

  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          size="icon-touch"
          aria-label={t("me")}
          className="rounded-full"
        >
          <Avatar className="size-9">
            <AvatarFallback className="bg-primary/10 font-semibold text-primary">
              {named ? initial : <Icon name="user" className="size-4" />}
            </AvatarFallback>
          </Avatar>
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="w-56">
        <div className="-m-2.5">
          <div className="mb-1 border-b border-border px-3 py-2">
            <div className="truncate text-sm font-semibold text-foreground">
              {user.name[locale]}
            </div>
            <div className="truncate text-xs capitalize text-muted-foreground">
              {sessionRoleLabels(sessionRoles, t, undefined, user.role)}
            </div>
          </div>
          <Button
            type="button"
            variant="ghost"
            size="default"
            onClick={() => router.push("/me")}
            className="w-full justify-start gap-2.5"
          >
            <Icon name="user" className="size-4 text-muted-foreground" />
            <span>{t("me")}</span>
          </Button>
          {onLogout && (
            <Button
              type="button"
              variant="ghost"
              size="default"
              onClick={onLogout}
              className="w-full justify-start gap-2.5 text-destructive hover:bg-destructive/10 hover:text-destructive"
            >
              <Icon name="logout" className="size-4" />
              <span>{t("logout")}</span>
            </Button>
          )}
        </div>
      </PopoverContent>
    </Popover>
  );
}
