"use client";

import type {
  Employee,
  EmployeeEvaluation,
  KpiScore,
  PeopleState,
} from "@falak/people";
import {
  clearLegacyPeopleState,
  createEmployee,
  findEvaluation,
  readLegacyPeopleState,
} from "@falak/people";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { opsApi } from "../../lib/api";
import { useAuthState, usePermissions } from "../../lib/auth";
import type { Locale } from "../../lib/i18n";
import { PeopleSync, type PeopleSyncStatus } from "../../lib/people-sync";

interface PeopleContextValue {
  state: PeopleState | null;
  ready: boolean;
  /** True when the records could not be loaded from the API. */
  loadFailed: boolean;
  /** Whether the last edit reached the API; see PeopleSync. */
  syncStatus: PeopleSyncStatus;
  period: string;
  setPeriod: (period: string) => void;
  setState: (next: PeopleState | ((prev: PeopleState) => PeopleState)) => void;
  evaluationFor: (
    employeeId: string,
    period?: string,
  ) => EmployeeEvaluation | undefined;
  setScore: (employeeId: string, metricId: string, score: KpiScore) => void;
  addEmployee: (input: Pick<Employee, "name"> & Partial<Employee>) => void;
  saveEmployee: (employee: Employee) => void;
}

const PeopleContext = createContext<PeopleContextValue | null>(null);

export function PeopleProvider({ children }: { children: ReactNode }) {
  const canManagePeople = useCanManagePeople();
  const auth = useAuthState();
  // Records an older build kept in this browser are imported only for an
  // account with at most one organization: the browser copy has no owner, so
  // with several organizations it could land in the wrong one.
  const mayImportLegacy =
    auth.status === "authenticated" && auth.session.orgs.length <= 1;
  const [state, setStateInternal] = useState<PeopleState | null>(null);
  const [ready, setReady] = useState(false);
  const [loadFailed, setLoadFailed] = useState(false);
  const [syncStatus, setSyncStatus] = useState<PeopleSyncStatus>("idle");
  const syncRef = useRef<PeopleSync | null>(null);
  const [period, setPeriod] = useState(() =>
    new Date().toISOString().slice(0, 7),
  );

  useEffect(() => {
    if (!canManagePeople) {
      setStateInternal(null);
      setReady(true);
      return;
    }
    let cancelled = false;
    setReady(false);
    setLoadFailed(false);
    const sync = new PeopleSync(opsApi, {
      onStatus: (status) => {
        if (!cancelled) setSyncStatus(status);
      },
      onRemoteState: (remote) => {
        if (!cancelled) setStateInternal(remote);
      },
    });
    syncRef.current = sync;
    const storage = typeof window === "undefined" ? null : window.localStorage;
    const legacy =
      storage && mayImportLegacy ? readLegacyPeopleState(storage) : null;
    sync
      .load(legacy)
      .then((loaded) => {
        if (cancelled) return;
        setStateInternal(loaded);
        if (storage && legacy) clearLegacyPeopleState(storage);
      })
      .catch(() => {
        if (!cancelled) setLoadFailed(true);
      })
      .finally(() => {
        if (!cancelled) setReady(true);
      });
    return () => {
      cancelled = true;
      if (syncRef.current === sync) syncRef.current = null;
    };
  }, [canManagePeople, mayImportLegacy]);

  const setState = useCallback(
    (next: PeopleState | ((prev: PeopleState) => PeopleState)) => {
      if (!canManagePeople) return;
      setStateInternal((prev) => {
        if (!prev) return prev;
        const resolved = typeof next === "function" ? next(prev) : next;
        syncRef.current?.save(resolved);
        return resolved;
      });
    },
    [canManagePeople],
  );

  const evaluationFor = useCallback(
    (employeeId: string, selectedPeriod = period) =>
      state ? findEvaluation(state, employeeId, selectedPeriod) : undefined,
    [period, state],
  );

  const setScore = useCallback(
    (employeeId: string, metricId: string, score: KpiScore) => {
      setState((previous) => {
        const evaluations = [...previous.evaluations];
        const index = evaluations.findIndex(
          (entry) => entry.employeeId === employeeId && entry.period === period,
        );
        const evaluation =
          index >= 0
            ? {
                ...evaluations[index]!,
                scores: { ...evaluations[index]!.scores, [metricId]: score },
              }
            : { employeeId, period, scores: { [metricId]: score } };
        if (index >= 0) evaluations[index] = evaluation;
        else evaluations.push(evaluation);
        return { ...previous, evaluations };
      });
    },
    [period, setState],
  );

  const addEmployee = useCallback(
    (input: Pick<Employee, "name"> & Partial<Employee>) => {
      const employee = createEmployee(input);
      setState((previous) => ({
        ...previous,
        employees: [...previous.employees, employee],
      }));
    },
    [setState],
  );

  const saveEmployee = useCallback(
    (employee: Employee) => {
      setState((previous) => ({
        ...previous,
        employees: previous.employees.map((row) =>
          row.id === employee.id ? employee : row,
        ),
      }));
    },
    [setState],
  );

  const value = useMemo(
    () => ({
      state,
      ready,
      loadFailed,
      syncStatus,
      period,
      setPeriod,
      setState,
      evaluationFor,
      setScore,
      addEmployee,
      saveEmployee,
    }),
    [
      state,
      ready,
      loadFailed,
      syncStatus,
      period,
      setState,
      evaluationFor,
      setScore,
      addEmployee,
      saveEmployee,
    ],
  );

  return (
    <PeopleContext.Provider value={value}>{children}</PeopleContext.Provider>
  );
}

export function usePeople(): PeopleContextValue {
  const context = useContext(PeopleContext);
  if (!context) throw new Error("usePeople must be used within PeopleProvider");
  return context;
}

/** Only holders of people.manage (Owner, Admin and Developer) read or change People data. */
export function useCanManagePeople(): boolean {
  return usePermissions().has("people.manage");
}

/** BCP 47 tag for number and date formatting in the current locale. */
export function localeTag(locale: Locale): string {
  return locale === "fa" ? "fa-IR" : "en-US";
}
