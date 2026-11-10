// Copied with note from apps/web/src/components/Icon.tsx for staff console
import {
  AlertTriangleIcon,
  ArrowDownTrayIcon,
  ArrowLeftIcon,
  ArrowRightOnRectangleIcon,
  ArrowsRightLeftIcon,
  BuildingOffice2Icon,
  CheckIcon,
  ChevronRightIcon,
  ClipboardDocumentListIcon,
  Cog6ToothIcon,
  CubeIcon,
  FunnelIcon,
  GlobeAltIcon,
  HomeIcon,
  InformationCircleIcon,
  LockIcon,
  MagnifyingGlassIcon,
  MenuIcon,
  PlusIcon,
  SwatchIcon,
  TagIcon,
  TrashIcon,
  UserIcon,
  UsersIcon,
  XMarkIcon,
} from "@manovaspace/ui";
import type { ComponentType, ReactNode, SVGProps } from "react";

export type IconName =
  | "home"
  | "box"
  | "history"
  | "settings"
  | "arrowIn"
  | "transfer"
  | "waste"
  | "consume"
  | "adjust"
  | "search"
  | "back"
  | "chevron"
  | "plus"
  | "check"
  | "warning"
  | "info"
  | "close"
  | "user"
  | "language"
  | "location"
  | "more"
  | "bell"
  | "menu"
  | "users"
  | "list"
  | "chart"
  | "receipt"
  | "camera"
  | "sort"
  | "filter"
  | "logout"
  | "swatch"
  | "lock"
  | "tag"
  | "building"
  | "requests"
  | "sliders";

const shared: Partial<
  Record<IconName, ComponentType<SVGProps<SVGSVGElement>>>
> = {
  home: HomeIcon,
  box: CubeIcon,
  settings: Cog6ToothIcon,
  arrowIn: ArrowDownTrayIcon,
  transfer: ArrowsRightLeftIcon,
  waste: TrashIcon,
  search: MagnifyingGlassIcon,
  back: ArrowLeftIcon,
  chevron: ChevronRightIcon,
  plus: PlusIcon,
  check: CheckIcon,
  warning: AlertTriangleIcon,
  info: InformationCircleIcon,
  close: XMarkIcon,
  user: UserIcon,
  language: GlobeAltIcon,
  menu: MenuIcon,
  users: UsersIcon,
  filter: FunnelIcon,
  logout: ArrowRightOnRectangleIcon,
  swatch: SwatchIcon,
  lock: LockIcon,
  tag: TagIcon,
  building: BuildingOffice2Icon,
  requests: ClipboardDocumentListIcon,
  sliders: Cog6ToothIcon,
};

const paths: Partial<Record<IconName, ReactNode>> = {
  history: (
    <>
      <path d="M3 12a9 9 0 1 0 3-6.7L3 8" />
      <path d="M3 3v5h5M12 7v5l3 2" />
    </>
  ),
  receipt: (
    <>
      <path d="M4 2v20l2-1 2 1 2-1 2 1 2-1 2 1 2-1 2 1V2l-2 1-2-1-2 1-2-1-2 1-2-1-2 1Z" />
      <path d="M8 7h8M8 11h8M8 15h5" />
    </>
  ),
  list: <path d="M9 6h11M9 12h11M9 18h11M4.5 6h.01M4.5 12h.01M4.5 18h.01" />,
};

interface IconProps extends SVGProps<SVGSVGElement> {
  name: IconName;
  className?: string;
}

export function Icon({ name, className = "size-4", ...rest }: IconProps) {
  const SharedIcon = shared[name];
  if (SharedIcon) {
    return <SharedIcon className={className} {...rest} />;
  }

  const path = paths[name];
  if (!path) return null;

  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
      aria-hidden="true"
      {...rest}
    >
      {path}
    </svg>
  );
}

export default Icon;
