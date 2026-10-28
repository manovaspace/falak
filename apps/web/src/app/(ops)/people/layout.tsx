"use client";

import type { ReactNode } from "react";
import { PeopleProvider } from "../../../components/people/people-provider";

export default function PeopleLayout({ children }: { children: ReactNode }) {
  return <PeopleProvider>{children}</PeopleProvider>;
}
