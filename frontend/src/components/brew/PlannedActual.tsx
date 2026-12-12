import type { BrewReport, PlannedActual as Comparison } from "../../api/types";
import { formatGravity, type UnitSystem } from "../../lib/format";
import { formatVolume } from "../../lib/measure";
import { gravityTolerance, onTarget, volumeTolerance } from "../../lib/brewDay";

export function PlannedActual({ brew, units }: { brew: BrewReport; units: UnitSystem }) {
  const rows: { label: string; value?: Comparison; show: (n: number) => string; tolerance: (planned: number) => number }[] = [
    { label: "Volume pré", value: brew.pre_boil_volume_l, show: (n) => formatVolume(n, units), tolerance: volumeTolerance },
    { label: "Gravidade pré", value: brew.pre_boil_gravity, show: formatGravity, tolerance: () => gravityTolerance },
    { label: "OG", value: brew.og, show: formatGravity, tolerance: () => gravityTolerance },
    { label: "Fermentador", value: brew.fermenter_volume_l, show: (n) => formatVolume(n, units), tolerance: volumeTolerance },
  ];

  return (
    <section aria-label="Previsto × real" className="flex flex-col rounded-lg border border-border">
      <h2 className="px-5 pb-3 pt-4 text-base font-semibold leading-5">Previsto × real</h2>
      <div className="flex gap-2 px-5 pb-2 text-xs font-medium text-muted-foreground">
        <span className="flex-1" />
        <span className="w-14 text-right">Previsto</span>
        <span className="w-14 text-right">Real</span>
      </div>
      {rows.map((r) => (
        <div key={r.label} className="flex items-center gap-2 border-t border-border px-5 py-2.5">
          <span className="flex-1 text-sm">{r.label}</span>
          <span className="w-14 text-right font-mono text-sm text-muted-foreground">{r.value ? r.show(r.value.planned) : "—"}</span>
          {r.value?.actual != null ? (
            <span className={`w-14 text-right font-mono text-sm font-semibold ${onTarget(r.value, r.tolerance(r.value.planned)) ? "text-success" : ""}`}>
              {r.show(r.value.actual)}
            </span>
          ) : (
            <span className="w-14 text-right font-mono text-sm text-ring">—</span>
          )}
        </div>
      ))}
      <div className="flex items-center gap-2 rounded-b-lg border-t border-border bg-muted px-5 py-3">
        <span className="flex-1 text-sm font-medium">Eficiência até aqui</span>
        <span className="font-mono text-sm font-semibold">
          {brew.efficiency == null ? "—" : `${Math.round(brew.efficiency * 100)} %`}
        </span>
      </div>
    </section>
  );
}
