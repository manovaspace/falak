"use client";

import { createContext, useContext } from "react";
import type { OperationAction } from "./store";

export interface OperationsContextValue {
  openAction: (action: OperationAction) => void;
  closeAction: () => void;
  activeAction: OperationAction | null;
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
