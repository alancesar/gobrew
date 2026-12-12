import { useUnits } from "../lib/units";

export function UnitToggle() {
  const { units, setUnits } = useUnits();
  const options = [
    ["metric", "Métrico"],
    ["imperial", "Imperial"],
  ] as const;

  return (
    <div className="flex rounded-md bg-muted p-0.5" role="group" aria-label="Sistema de unidades">
      {options.map(([value, label]) => (
        <button
          key={value}
          type="button"
          aria-pressed={units === value}
          onClick={() => setUnits(value)}
          className={`rounded px-3 py-1.5 text-xs font-medium ${
            units === value ? "bg-background shadow-sm" : "text-muted-foreground"
          }`}
        >
          {label}
        </button>
      ))}
    </div>
  );
}
