import type { Range, Recipe, Verdict } from "../../api/types";
import { colorLabel, formatABV, formatGravity, formatIBU, formatColor } from "../../lib/format";
import { buguLabel, buguPosition, rulerBand, rulerPosition, verdictLabel } from "../../lib/measure";
import { useUnits } from "../../lib/units";

const num = "font-mono tabular-nums";

/** A value on the ruler of a style range; `track` colors the bar. */
export function Ruler({ value, range, verdict, track = "bg-muted" }: { value: number; range?: Range; verdict: Verdict; track?: string }) {
  if (!range) return <div className={`h-1.5 rounded-full ${track}`} />;

  const marker = rulerPosition(value, range) * 100;
  const tone = verdict === "within" ? "bg-success/30" : "bg-destructive/20";

  return (
    <div className={`relative h-1.5 rounded-full ${track}`} data-testid="ruler">
      <div
        className={`absolute inset-y-0 rounded-full ${tone}`}
        style={{ left: `${rulerBand.start * 100}%`, width: `${(rulerBand.end - rulerBand.start) * 100}%` }}
      />
      <div
        className="absolute -top-[3px] h-3 w-[3px] rounded-sm bg-foreground"
        style={{ left: `calc(${marker}% - 1px)` }}
      />
    </div>
  );
}

function Vital({
  label,
  value,
  unit,
  verdict,
  range,
  rangeText,
  measure,
  accent,
}: {
  label: string;
  value: number;
  unit?: string;
  verdict: Verdict;
  range?: Range;
  rangeText: string;
  measure: string;
  accent?: boolean;
}) {
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-2.5 border-b border-r border-border px-4 py-4 even:border-r-0 lg:border-b-0 lg:border-r lg:px-5 lg:last:border-r-0">
      <div className="flex items-center justify-between text-[11px] uppercase tracking-[0.06em] text-muted-foreground">
        <span>{label}</span>
        {verdict !== "unknown" && (
          <span className={verdict === "within" ? "text-success" : "text-destructive"}>
            {verdictLabel[verdict]}
          </span>
        )}
      </div>
      <div className={`${num} text-2xl leading-8 lg:text-3xl ${accent ? "text-primary" : ""}`}>
        {measure}
        {unit && <span className="ml-1 text-sm text-muted-foreground">{unit}</span>}
      </div>
      <Ruler value={value} range={range} verdict={verdict} />
      <div className={`${num} text-xs text-muted-foreground`}>{rangeText}</div>
    </div>
  );
}

const rangeOf = (r: Range | undefined, f: (n: number) => string) =>
  r ? `${f(r.min)} – ${f(r.max)}` : "sem faixa";

export function Vitals({ recipe }: { recipe: Recipe }) {
  const { units } = useUnits();
  const stats = recipe.stats;
  const style = recipe.style;

  if (!stats) {
    return (
      <p className="rounded-lg border border-border p-5 text-muted-foreground">
        Adicione fermentáveis e lúpulos para calcular OG, FG, IBU e cor.
      </p>
    );
  }

  const colorRange = style?.color
    ? { min: units === "metric" ? style.color.min.ebc : style.color.min.srm, max: units === "metric" ? style.color.max.ebc : style.color.max.srm }
    : undefined;
  const colorValue = units === "metric" ? stats.color.ebc : stats.color.srm;
  const v = stats.style;

  return (
    <section aria-label="Estatísticas" className="grid grid-cols-2 overflow-hidden rounded-xl border border-border lg:flex">
      <Vital label="OG" measure={formatGravity(stats.og)} value={stats.og} verdict={v.og} range={style?.og} rangeText={rangeOf(style?.og, formatGravity)} />
      <Vital label="FG" measure={formatGravity(stats.fg)} value={stats.fg} verdict={v.fg} range={style?.fg} rangeText={rangeOf(style?.fg, formatGravity)} />
      <Vital
        label="ABV"
        measure={formatABV(stats.abv).replace(" %", "")}
        unit="%"
        value={stats.abv}
        verdict={v.alcohol_by_volume}
        range={style?.alcohol_by_volume}
        rangeText={rangeOf(style?.alcohol_by_volume, (n) => formatABV(n).replace(" %", ""))}
      />
      <Vital label="IBU" measure={formatIBU(stats.ibu)} value={stats.ibu} verdict={v.bitterness} range={style?.bitterness} rangeText={rangeOf(style?.bitterness, formatIBU)} accent />
      <Vital
        label={`Cor · ${colorLabel(units)}`}
        measure={formatColor(stats.color, units)}
        value={colorValue}
        verdict={v.color}
        range={colorRange}
        rangeText={colorRange ? `${colorRange.min.toFixed(1).replace(".", ",")} – ${colorRange.max.toFixed(1).replace(".", ",")}` : "sem faixa"}
      />
      <div className="flex min-w-0 flex-1 flex-col gap-2.5 px-4 py-4 lg:px-5">
        <div className="text-[11px] uppercase tracking-[0.06em] text-muted-foreground">BU:GU</div>
        <div className={`${num} text-2xl leading-8 lg:text-3xl`}>
          {stats.bu_gu.toFixed(2).replace(".", ",")}
          <span className="ml-2 font-sans text-xs text-muted-foreground">{buguLabel(stats.bu_gu)}</span>
        </div>
        <div className="relative h-1.5 rounded-full bg-muted">
          <div className="absolute -top-[3px] h-3 w-[3px] rounded-sm bg-foreground" style={{ left: `${buguPosition(stats.bu_gu) * 100}%` }} />
        </div>
        <div className="flex justify-between text-xs text-muted-foreground">
          <span>maltada</span>
          <span>lupulada</span>
        </div>
      </div>
    </section>
  );
}
