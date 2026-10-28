"use client";

import type {
  Employee,
  EmployeeEvaluation,
  KpiScore,
  PeopleState,
} from "@fryto/ops-people";
import {
  createEmployee,
  findEvaluation,
  loadPeopleState,
  savePeopleState,
} from "@fryto/ops-people";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";
import { usePermissions } from "../../lib/auth";
import type { Locale } from "../../lib/i18n";

interface PeopleContextValue {
  state: PeopleState | null;
  ready: boolean;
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
  const [state, setStateInternal] = useState<PeopleState | null>(null);
  const [ready, setReady] = useState(false);
  const [period, setPeriod] = useState(() =>
    new Date().toISOString().slice(0, 7),
  );

  useEffect(() => {
    if (!canManagePeople) {
      setStateInternal(null);
      setReady(true);
      return;
    }
    setStateInternal(loadPeopleState());
    setReady(true);
  }, [canManagePeople]);

  const setState = useCallback(
    (next: PeopleState | ((prev: PeopleState) => PeopleState)) => {
      if (!canManagePeople) return;
      setStateInternal((prev) => {
        if (!prev) return prev;
        const resolved = typeof next === "function" ? next(prev) : next;
        savePeopleState(resolved);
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

/** Only managers (Admin and Developer roles) can read or change People data. */
export function useCanManagePeople(): boolean {
  return usePermissions().has("users.staff.manage");
}

/** BCP 47 tag for number and date formatting in the current locale. */
export function localeTag(locale: Locale): string {
  return locale === "fa" ? "fa-IR" : "en-US";
}
