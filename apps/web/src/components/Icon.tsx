import {
  AlertTriangleIcon,
  ArrowDownTrayIcon,
  ArrowLeftIcon,
  ArrowRightOnRectangleIcon,
  ArrowsRightLeftIcon,
  CheckIcon,
  ChevronRightIcon,
  ChevronUpDownIcon,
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
  TruckIcon,
  UserIcon,
  UsersIcon,
  WalletIcon,
  XMarkIcon,
} from "@manovaspace/ui";
import type { ComponentType, ReactNode, SVGProps } from "react";

export type { IconName } from "../lib/icon-name";

import type { IconName } from "../lib/icon-name";

// Names with an @manovaspace/ui icon render the shared Lucide glyph.
const shared: Partial<
  Record<IconName, ComponentType<SVGProps<SVGSVGElement>>>
> = {
  home: HomeIcon,
  box: CubeIcon,
  settings: Cog6ToothIcon,
  arrowIn: ArrowDownTrayIcon,
  transfer: ArrowsRightLeftIcon,
  switch: ChevronUpDownIcon,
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
  wallet: WalletIcon,
  truck: TruckIcon,
};

// Names still missing from @manovaspace/ui. Move each to the library, then delete it here.
const paths: Partial<Record<IconName, ReactNode>> = {
  history: (
    <>
      <path d="M3 12a9 9 0 1 0 3-6.7L3 8" />
      <path d="M3 3v5h5M12 7v5l3 2" />
    </>
  ),
  consume: (
    <>
      <path d="M7 3v8M4 3v5a3 3 0 0 0 6 0V3M7 11v10M17 3v18M17 3a4 7 0 0 0 0 14" />
    </>
  ),
  adjust: (
    <>
      <path d="M4 7h10M18 7h2M14 4v6M4 17h2M10 17h10M6 14v6" />
    </>
  ),
  location: (
    <>
      <path d="M20 10c0 5-8 11-8 11S4 15 4 10a8 8 0 1 1 16 0Z" />
      <circle cx="12" cy="10" r="2.5" />
    </>
  ),
  bell: (
    <>
      <path d="M6 9a6 6 0 0 1 12 0c0 6 2.5 7.5 2.5 7.5h-17S6 15 6 9Z" />
      <path d="M10 20a2 2 0 0 0 4 0" />
    </>
  ),
  list: <path d="M9 6h11M9 12h11M9 18h11M4.5 6h.01M4.5 12h.01M4.5 18h.01" />,
  more: (
    <>
      <circle cx="5" cy="12" r="1" />
      <circle cx="12" cy="12" r="1" />
      <circle cx="19" cy="12" r="1" />
    </>
  ),
  chart: (
    <>
      <path d="M3 3v18h18" />
      <path d="m19 9-5 5-4-4-3 3" />
    </>
  ),
  receipt: (
    <>
      <path d="M4 2v20l2-1 2 1 2-1 2 1 2-1 2 1 2-1 2 1V2l-2 1-2-1-2 1-2-1-2 1-2-1-2 1Z" />
      <path d="M8 7h8M8 11h8M8 15h5" />
    </>
  ),
  camera: (
    <>
      <path d="M14.5 4h-5L7 7H4a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2h-3l-2.5-3z" />
      <circle cx="12" cy="13" r="3" />
    </>
  ),
  sort: (
    <path d="M7 20V4M3.5 7.5 7 4l3.5 3.5M17 4v16M13.5 16.5 17 20l3.5-3.5" />
  ),
  apps: (
    <>
      <rect x="3" y="3" width="7" height="7" rx="1.5" />
      <rect x="14" y="3" width="7" height="7" rx="1.5" />
      <rect x="3" y="14" width="7" height="7" rx="1.5" />
      <rect x="14" y="14" width="7" height="7" rx="1.5" />
    </>
  ),
  edit: (
    <>
      <path d="M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z" />
      <path d="m15 5 4 4" />
    </>
  ),
  eye: (
    <>
      <path d="M2 12s3-7 10-7 10 7 10 7-3 7-10 7-10-7-10-7Z" />
      <circle cx="12" cy="12" r="3" />
    </>
  ),
  "eye-off": (
    <>
      <path d="M9.88 9.88a3 3 0 1 0 4.24 4.24" />
      <path d="M10.73 5.08A10.43 10.43 0 0 1 12 5c7 0 10 7 10 7a13.16 13.16 0 0 1-1.67 2.68" />
      <path d="M6.61 6.61A13.526 13.526 0 0 0 2 12s3 7 10 7a9.74 9.74 0 0 0 5.39-1.61" />
      <line x1="2" x2="22" y1="2" y2="22" />
    </>
  ),
  arrowOut: <path d="M12 19V5M5 12l7-7 7 7" />,
  paperclip: (
    <path d="m21.44 11.05-9.19 9.19a6 6 0 0 1-8.49-8.49l8.57-8.57A4 4 0 1 1 18 8.84l-8.59 8.57a2 2 0 0 1-2.83-2.83l8.49-8.48" />
  ),
  undo: (
    <>
      <path d="M9 14 4 9l5-5" />
      <path d="M4 9h10.5a5.5 5.5 0 0 1 0 11H11" />
    </>
  ),
  flag: <path d="M5 21V4M5 4h12l-2.5 4L17 12H5" />,
  statusUnpaid: (
    <>
      <circle cx="12" cy="12" r="9" />
      <path d="M8 12h8" />
    </>
  ),
  statusPartial: (
    <>
      <circle cx="12" cy="12" r="9" />
      <path d="M12 3a9 9 0 0 1 0 18z" fill="currentColor" />
    </>
  ),
  statusVoid: (
    <>
      <circle cx="12" cy="12" r="9" />
      <path d="m5.6 18.4 12.8-12.8" />
    </>
  ),
};

export default function Icon({
  name,
  ...props
}: SVGProps<SVGSVGElement> & { name: IconName }) {
  const Shared = shared[name];
  if (Shared) {
    return (
      <Shared
        data-icon={name}
        strokeWidth="1.8"
        aria-hidden="true"
        {...props}
      />
    );
  }
  return (
    <svg
      data-icon={name}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      {...props}
    >
      {paths[name]}
    </svg>
  );
}
