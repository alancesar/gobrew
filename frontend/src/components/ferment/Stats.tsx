import { Badge } from "@/components/ui/badge";
import { Card } from "@/components/ui/card";
import type { BatchReport, Reading } from "../../api/types";
import { formatABV, formatGravity, type UnitSystem } from "../../lib/format";
import { formatTemperature, fromApiTemperature, temperatureUnit } from "../../lib/measure";

const one = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 1, maximumFractionDigits: 1 });

function Stat({ label, value, children, tone }: { label: string; value: string; children: React.ReactNode; tone?: string }) {
  return (
    <div className="flex flex-col gap-1.5 p-5">
      <span className="text-[11px] font-medium uppercase tracking-[0.06em] text-muted-foreground">{label}</span>
      <span className={`font-mono text-[28px] font-semibold leading-none ${tone ?? ""}`}>{value}</span>
      <span className="text-xs text-muted-foreground">{children}</span>
    </div>
  );
}

/** Gravity today, apparent attenuation, ABV so far and temperature, each against the plan. */
export function Stats({ report, last, units }: { report: BatchReport; last?: Reading; units: UnitSystem }) {
  const f = report.fermentation;
  if (!f) return null;

  const og = report.brew?.og;
  const raw = last
    ? last.gravity_unit === "brix"
      ? `${one.format(last.gravity ?? 0)} °Bx corrigido`
      : "densímetro"
    : "sem leituras";
  const range = f.target_temperature_c;
  const target = `${Math.round(fromApiTemperature(range.min, units))}–${Math.round(fromApiTemperature(range.max, units))} ${temperatureUnit(units)}`;

  return (
    <Card className="grid grid-cols-2 gap-0 divide-border p-0 max-lg:divide-y lg:grid-cols-4 lg:divide-x">
      <Stat label="Gravidade hoje" value={f.gravity === null ? "—" : formatGravity(f.gravity)}>
        {raw}
        {og && ` · OG ${formatGravity(og.actual ?? og.planned)}`}
      </Stat>
      <Stat label="Atenuação aparente" value={f.attenuation.actual === null ? "—" : `${Math.round(f.attenuation.actual * 100)} %`}>
        esperado {Math.round(f.attenuation.planned * 100)} %
      </Stat>
      <Stat label="ABV até agora" value={f.alcohol.actual === null ? "—" : formatABV(f.alcohol.actual)} tone="text-primary">
        previsto {formatABV(f.alcohol.planned)}
      </Stat>
      <Stat label="Temperatura" value={f.temperature_c === null ? "—" : formatTemperature(f.temperature_c, units)}>
        {f.temperature_c !== null && (
          <Badge variant="secondary" className={f.in_range ? "bg-success-soft text-success" : "bg-destructive-soft text-destructive"}>
            {f.in_range ? "no alvo" : "fora do alvo"} · {target}
          </Badge>
        )}
        {f.temperature_c === null && target}
      </Stat>
    </Card>
  );
}
