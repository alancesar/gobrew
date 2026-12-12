import { createContext, useContext, useState, type ReactNode } from "react";
import type { UnitSystem } from "./format";

const key = "gobrew.units";

interface Units {
  units: UnitSystem;
  setUnits: (u: UnitSystem) => void;
}

const UnitsContext = createContext<Units>({
  units: "metric",
  setUnits: () => {},
});

export function UnitsProvider({ children }: { children: ReactNode }) {
  const [units, set] = useState<UnitSystem>(
    () => (localStorage.getItem(key) as UnitSystem | null) ?? "metric",
  );
  const setUnits = (u: UnitSystem) => {
    localStorage.setItem(key, u);
    set(u);
  };

  return (
    <UnitsContext.Provider value={{ units, setUnits }}>
      {children}
    </UnitsContext.Provider>
  );
}

export const useUnits = () => useContext(UnitsContext);
