"use client";

import type { ReactNode } from "react";
import { PeopleSyncNotice } from "../../../features/people/PeopleSyncNotice";
import { PeopleProvider } from "../../../features/people/people-provider";

export default function PeopleLayout({ children }: { children: ReactNode }) {
  return (
    <PeopleProvider>
      <PeopleSyncNotice />
      {children}
    </PeopleProvider>
  );
}
