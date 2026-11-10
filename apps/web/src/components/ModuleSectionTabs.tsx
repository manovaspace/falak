"use client";

import { usePathname } from "next/navigation";
import { locatePage } from "../lib/navigation";
import type { ModuleSection } from "../modules/types";
import ModuleNavbar from "./ModuleNavbar";

/**
 * Module navigation bar: replaces the old horizontal scrolling tab strip
 * with a structured module navbar and menu with return-to-workspace trigger.
 */
export default function ModuleSectionTabs({
  label: _label,
  sections,
  activeKey,
}: {
  label: string;
  sections: readonly ModuleSection[];
  /** Key of the section the pathname sits in, from the manifest match. */
  activeKey: string | null;
}) {
  const pathname = usePathname();
  const { module } = locatePage(pathname);
  if (!module) return null;

  return (
    <ModuleNavbar module={module} sections={sections} activeKey={activeKey} />
  );
}
