"use client";

import { createContext, useContext } from "react";
import type { ActionType } from "./store";

export interface OperationsContextValue {
  openAction: (action: ActionType) => void;
  closeAction: () => void;
  activeAction: ActionType | null;
}

export const OperationsContext = createContext<OperationsContextValue | null>(
  null,
);

export function useOperations(): OperationsContextValue {
  const context = useContext(OperationsContext);
  if (!context) {
    throw new Error("useOperations must be used within an OperationsProvider");
  }
  return context;
}
