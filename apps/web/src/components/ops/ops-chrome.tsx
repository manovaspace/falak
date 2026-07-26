"use client";

import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useMemo,
  useState,
} from "react";

type OpsChromeValue = {
  searchOpen: boolean;
  setSearchOpen: (open: boolean) => void;
  searchQuery: string;
  setSearchQuery: (q: string) => void;
  filtersOpen: boolean;
  setFiltersOpen: (open: boolean) => void;
  toggleSearch: () => void;
  toggleFilters: () => void;
};

const OpsChromeContext = createContext<OpsChromeValue | null>(null);

export function OpsChromeProvider({ children }: { children: ReactNode }) {
  const [searchOpen, setSearchOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const [filtersOpen, setFiltersOpen] = useState(false);

  const toggleSearch = useCallback(() => {
    setSearchOpen((prev) => {
      if (prev) setSearchQuery("");
      return !prev;
    });
  }, []);

  const toggleFilters = useCallback(() => {
    setFiltersOpen((prev) => !prev);
  }, []);

  const value = useMemo(
    () => ({
      searchOpen,
      setSearchOpen,
      searchQuery,
      setSearchQuery,
      filtersOpen,
      setFiltersOpen,
      toggleSearch,
      toggleFilters,
    }),
    [searchOpen, searchQuery, filtersOpen, toggleSearch, toggleFilters],
  );

  return (
    <OpsChromeContext.Provider value={value}>
      {children}
    </OpsChromeContext.Provider>
  );
}

export function useOpsChrome(): OpsChromeValue {
  const ctx = useContext(OpsChromeContext);
  if (!ctx) {
    throw new Error("useOpsChrome must be used within OpsChromeProvider");
  }
  return ctx;
}
