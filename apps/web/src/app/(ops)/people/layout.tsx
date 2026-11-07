"use client";

import type { ReactNode } from "react";
import { PeopleSyncNotice } from "../../../components/people/PeopleSyncNotice";
import { PeopleProvider } from "../../../components/people/people-provider";

export default function PeopleLayout({ children }: { children: ReactNode }) {
  return (
    <PeopleProvider>
      <PeopleSyncNotice />
      {children}
    </PeopleProvider>
  );
}
