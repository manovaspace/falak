import type { AnchorHTMLAttributes, MouseEvent, ReactNode } from "react";
import { navigateTo } from "./next-navigation";

type HrefObject = {
  pathname?: string | null;
  query?: Record<string, string | number | boolean | undefined | null>;
};

export type LinkProps = Omit<
  AnchorHTMLAttributes<HTMLAnchorElement>,
  "href"
> & {
  href: string | HrefObject;
  prefetch?: boolean;
  replace?: boolean;
  scroll?: boolean;
  children?: ReactNode;
};

function resolveHref(href: string | HrefObject): string {
  if (typeof href === "string") return href;
  const pathname = href.pathname ?? "/";
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(href.query ?? {})) {
    if (value !== undefined && value !== null) {
      params.set(key, String(value));
    }
  }
  const search = params.toString();
  return search ? `${pathname}?${search}` : pathname;
}

export default function Link({
  href,
  prefetch: _prefetch,
  replace = false,
  scroll: _scroll,
  onClick,
  children,
  ...rest
}: LinkProps) {
  const target = resolveHref(href);
  const handleClick = (event: MouseEvent<HTMLAnchorElement>) => {
    onClick?.(event);
    if (event.defaultPrevented) return;
    if (
      event.metaKey ||
      event.ctrlKey ||
      event.shiftKey ||
      event.altKey ||
      rest.target === "_blank"
    ) {
      return;
    }
    if (/^[a-z][a-z0-9+.-]*:/i.test(target)) return;
    event.preventDefault();
    navigateTo(target, { replace });
  };

  return (
    <a href={target} onClick={handleClick} {...rest}>
      {children}
    </a>
  );
}
