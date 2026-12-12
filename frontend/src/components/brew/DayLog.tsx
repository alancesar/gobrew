import { Plus } from "lucide-react";
import type { Measurement } from "../../api/types";
import { formatClock, formatGravity, stageLabel, type UnitSystem } from "../../lib/format";
import { formatTemperature, formatVolume } from "../../lib/measure";

const one = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 1, maximumFractionDigits: 1 });
const two = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 1, maximumFractionDigits: 2 });

/** The values of a measurement on one line: "28,4 L · 1,041". */
export function measurementValue(m: Measurement, units: UnitSystem) {
  const parts: string[] = [];

  if (m.volume_l !== undefined) parts.push(formatVolume(m.volume_l, units));
  if (m.temperature_c !== undefined) parts.push(formatTemperature(m.temperature_c, units));
  if (m.ph !== undefined) parts.push(two.format(m.ph));
  if (m.gravity !== undefined) parts.push(m.gravity_unit === "brix" ? `${one.format(m.gravity)} °Bx` : formatGravity(m.gravity));

  return parts.join(" · ");
}

export function DayLog({
  measurements,
  units,
  onAdd,
  onEdit,
}: {
  measurements: Measurement[];
  units: UnitSystem;
  onAdd: () => void;
  onEdit: (m: Measurement) => void;
}) {
  return (
    <section aria-label="Registros do dia" className="flex flex-col rounded-lg border border-border">
      <div className="flex items-center justify-between px-5 py-4">
        <div className="flex flex-col gap-0.5">
          <h2 className="text-base font-semibold leading-5">Registros do dia</h2>
          <p className="text-[13px] text-muted-foreground">Edite qualquer etapa, em qualquer ordem</p>
        </div>
        <button type="button" onClick={onAdd} className="flex h-8 items-center gap-1.5 rounded-md border border-border px-3 text-[13px] font-medium hover:bg-muted">
          <Plus className="size-3.5" /> Medição
        </button>
      </div>
      {measurements.length === 0 ? (
        <p className="border-t border-border px-5 py-6 text-sm text-muted-foreground">Nenhuma medição ainda. Registre volume, temperatura, pH ou gravidade quando medir.</p>
      ) : (
        <table className="w-full border-t border-border text-left">
          <thead className="bg-muted text-xs font-medium text-muted-foreground">
            <tr className="h-9 border-b border-border">
              <th className="w-[68px] pl-5 font-medium">Hora</th>
              <th className="w-[104px] font-medium">Etapa</th>
              <th className="font-medium">Registro</th>
              <th className="pr-5 text-right font-medium">Valor</th>
            </tr>
          </thead>
          <tbody>
            {measurements.map((m) => (
              <tr key={m.id} className="h-11 border-b border-border last:border-b-0 hover:bg-muted/50">
                <td className="pl-5 font-mono text-xs text-muted-foreground">{formatClock(m.taken_at)}</td>
                <td className="text-sm text-muted-foreground">{stageLabel(m.stage)}</td>
                <td className="text-sm">
                  <button type="button" onClick={() => onEdit(m)} aria-label={`Editar medição: ${m.description || stageLabel(m.stage)}`} className="text-left hover:underline">
                    {m.description || "—"}
                  </button>
                </td>
                <td className="pr-5 text-right font-mono text-sm">{measurementValue(m, units)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}
