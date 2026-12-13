import { Card } from "@/components/ui/card";
import type { ResultReport } from "../../api/types";
import { BeerSwatch } from "../BeerSwatch";
import { formatABV } from "../../lib/format";
import { gravityPoints } from "../../lib/packaging";

const sign = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 1, maximumFractionDigits: 1, signDisplay: "exceptZero" });
const whole = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 0 });

function Figure({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex flex-col gap-1">
      <span className="text-xs text-background/60">{label}</span>
      <span className="font-mono text-sm font-semibold">{value}</span>
    </div>
  );
}

/** The finished beer: planned against actual, from the original gravity to the final one. */
export function ResultCard({ result, number, hex }: { result: ResultReport; number: number; hex?: string }) {
  const known = result.abv.actual !== null;
  const abv = result.abv.actual ?? result.abv.planned;
  const abw = result.abw.actual ?? result.abw.planned;
  const attenuation = result.attenuation.actual ?? result.attenuation.planned;
  const og = result.og.actual ?? result.og.planned;
  const fg = result.fg.actual ?? result.fg.planned;
  const delta = known ? (result.abv.actual! - result.abv.planned) * 100 : null;

  return (
    <Card role="region" aria-label="Resultado do lote" className="gap-4 bg-foreground text-background ring-0">
      <div className="flex items-center justify-between px-5 text-[11px] font-medium uppercase tracking-[0.06em] text-background/60">
        <span>Resultado do lote #{String(number).padStart(2, "0")}</span>
        <BeerSwatch hex={hex} size={12} />
      </div>
      <div className="flex items-baseline gap-2 px-5">
        <span className="font-mono text-5xl font-semibold leading-none tracking-tight">{formatABV(abv).replace(" %", "")}</span>
        <span className="text-lg text-background/60">% ABV</span>
      </div>
      <p className="px-5 text-[13px] text-background/60">
        {known
          ? `previsto ${formatABV(result.abv.planned)}${delta === null ? "" : ` · ${sign.format(delta)} pp`}`
          : "estimado: registre a FG para ver o resultado real"}
      </p>
      <div className="mx-5 grid grid-cols-3 gap-3 border-t border-background/15 pt-4">
        <Figure label="ABW" value={formatABV(abw)} />
        <Figure label="Atenuação" value={`${whole.format(attenuation * 100)} %`} />
        <Figure label="OG → FG" value={`${gravityPoints(og)} → ${gravityPoints(fg)}`} />
      </div>
    </Card>
  );
}
