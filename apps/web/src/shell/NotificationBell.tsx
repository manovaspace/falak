"use client";

import { Button } from "@manovaspace/ui";
import Icon from "../components/Icon";
import { badgeText } from "../features/notifications";
import { useI18n } from "../lib/i18n";

type NotificationBellProps = {
  /** Unread notifications plus stock alerts; null or zero hides the badge. */
  count: number | null;
  open: boolean;
  onOpen: () => void;
};

/** The shell bell. Every signed-in member sees it; the badge caps at "99+". */
export default function NotificationBell({
  count,
  open,
  onOpen,
}: NotificationBellProps) {
  const { t, localizeDigits } = useI18n();
  const label = t("notificationBellLabel");
  return (
    <Button
      type="button"
      variant="ghost"
      size="icon-touch"
      className="relative"
      aria-label={label}
      title={label}
      aria-haspopup="dialog"
      aria-expanded={open}
      onClick={onOpen}
    >
      <Icon name="bell" />
      {count !== null && count > 0 && (
        <span className="absolute top-0.5 end-0.5 flex h-5 min-w-5 items-center justify-center rounded-full bg-destructive px-1 text-xs font-bold text-destructive-foreground shadow-xs">
          {localizeDigits(badgeText(count))}
        </span>
      )}
    </Button>
  );
}
