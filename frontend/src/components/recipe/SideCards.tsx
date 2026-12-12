import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { api, type IbuRequest } from "../../api/client";
import type { Batch, Recipe } from "../../api/types";
import { colorLabel, formatColor, formatDay, formatGravity, statusLabel } from "../../lib/format";
import { formatVolume } from "../../lib/measure";
import { useUnits } from "../../lib/units";

const card = "rounded-xl border border-border p-5";

/** The beer color name for an SRM value. */
export function colorName(srm: number) {
  if (srm < 4) return "Palha";
  if (srm < 8) return "Dourado";
  if (srm < 12) return "Âmbar dourado";
  if (srm < 18) return "Âmbar";
  if (srm < 25) return "Cobre escuro";
  if (srm < 35) return "Marrom";
  return "Preto";
}

export function ColorCard({ recipe }: { recipe: Recipe }) {
  const { units } = useUnits();
  const s = recipe.stats;
  if (!s) return null;

  return (
    <section className={`${card} flex gap-4 bg-primary-soft/40`} aria-label="Cor estimada">
      <span
        aria-hidden
        className="h-[110px] w-[60px] shrink-0 rounded-b-xl rounded-t-sm border border-border"
        style={{ background: `linear-gradient(#fff7e6 0 18%, ${s.color.hex} 18%)` }}
      />
      <div className="flex min-w-0 flex-col justify-center gap-3">
        <div>
          <div className="text-[11px] uppercase tracking-[0.06em] text-muted-foreground">Cor estimada · Morey</div>
          <div className="text-lg font-semibold">{colorName(s.color.srm)}</div>
          <div className="font-mono text-xs text-muted-foreground">
            {formatColor(s.color, units)} {colorLabel(units)} · {formatColor(s.color, units === "metric" ? "imperial" : "metric")} {colorLabel(units === "metric" ? "imperial" : "metric")}
          </div>
        </div>
        <div>
          <div className="text-[11px] uppercase tracking-[0.06em] text-muted-foreground">Pré-fervura</div>
          <div className="font-mono text-lg font-semibold">{formatGravity(s.pre_boil_gravity)}</div>
          <div className="text-xs text-muted-foreground">em {formatVolume(recipe.equipment.pre_boil_volume_l, units)}</div>
        </div>
      </div>
    </section>
  );
}

const formulas: [string, string][] = [
  ["tinseth", "Tinseth"],
  ["rager", "Rager"],
  ["daniels", "Daniels"],
  ["garetz", "Garetz"],
];

function ibuRequest(r: Recipe, method: string): IbuRequest | undefined {
  const s = r.stats;
  if (!s || r.hops.length === 0) return undefined;
  const eq = r.equipment;

  return {
    method,
    wort_gravity: s.post_boil_gravity,
    wort_volume_l: eq.post_boil_volume_l || eq.batch_size_l,
    batch_size_l: eq.batch_size_l,
    elevation_m: eq.elevation_m ?? 0,
    hops: r.hops
      .filter((h) => h.quantity_g > 0 && h.alpha_acids > 0)
      .map((h) => ({
        quantity_g: h.quantity_g,
        alpha_acids: h.alpha_acids,
        form: h.form,
        application: h.application,
        duration: h.duration,
      })),
  };
}

export function IbuMethodsCard({ recipe }: { recipe: Recipe }) {
  const current = recipe.equipment.bitterness_method;
  const results = useQuery({
    queryKey: ["ibu-methods", recipe.id, recipe.equipment, recipe.hops, recipe.stats?.post_boil_gravity],
    queryFn: () =>
      Promise.all(
        formulas.map(async ([method]) => {
          const body = ibuRequest(recipe, method);
          if (!body) return [method, undefined] as const;
          try {
            return [method, (await api.ibu(body)).ibu] as const;
          } catch {
            return [method, undefined] as const;
          }
        }),
      ),
    enabled: !!recipe.stats && recipe.hops.length > 0,
  });
  const values = new Map(results.data ?? []);
  const max = Math.max(1, ...[...values.values()].filter((v): v is number => v !== undefined));

  return (
    <section className={card} aria-label="Amargor por fórmula">
      <h2 className="text-base font-semibold">Amargor por fórmula</h2>
      <p className="mb-3 text-xs text-muted-foreground">Só adições na fervura contam</p>
      <ul className="flex flex-col gap-2.5">
        {formulas.map(([method, name]) => {
          const v = values.get(method);

          return (
            <li key={method}>
              <div className="flex items-baseline justify-between">
                <span className={method === current ? "font-medium" : "text-muted-foreground"}>
                  {name} {method === current && <span className="text-xs text-primary">em uso</span>}
                </span>
                <span className="font-mono text-sm">{v === undefined ? "—" : v.toFixed(1).replace(".", ",")}</span>
              </div>
              {v !== undefined && (
                <div className="mt-1 h-1 rounded-full bg-muted">
                  <div className={`h-1 rounded-full ${method === current ? "bg-primary" : "bg-ring"}`} style={{ width: `${(v / max) * 100}%` }} />
                </div>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}

export function TimelineCard({ batch, recipeID }: { batch?: Batch; recipeID: number }) {
  const report = useQuery({
    queryKey: ["report", batch?.id],
    queryFn: () => api.batchReport(batch!.id),
    enabled: !!batch && batch.status !== "planned",
  });

  if (!batch) {
    return (
      <section className={card} aria-label="Linha do tempo">
        <h2 className="text-base font-semibold">Nenhum lote ainda</h2>
        <p className="mt-1 text-[13px] text-muted-foreground">Use “Novo lote” para planejar a primeira brassagem.</p>
      </section>
    );
  }

  const r = report.data;
  const og = r?.brew?.og?.actual;
  const steps = [
    { name: "Brassagem", detail: batch.brewed_on ? `${formatDay(batch.brewed_on)}${og ? ` · OG real ${formatGravity(og)}` : ""}` : batch.planned_on ? `Planejada para ${formatDay(batch.planned_on)}` : "Sem data", done: !!batch.brewed_on },
    { name: "Fermentação primária", detail: r?.fermentation?.gravity ? `Hoje ${formatGravity(r.fermentation.gravity)}${r.fermentation.temperature_c != null ? ` · ${Math.round(r.fermentation.temperature_c)} °C` : ""}` : "—", done: !!batch.packaged_on || batch.status === "conditioning" || batch.status === "completed", current: batch.status === "fermenting" },
    { name: "Envase", detail: batch.packaged_on ? formatDay(batch.packaged_on) : "Ainda não envasado", done: !!batch.packaged_on },
  ];

  return (
    <section className={card} aria-label="Linha do tempo">
      <div className="flex items-center justify-between">
        <h2 className="text-base font-semibold">Lote #{String(batch.number).padStart(2, "0")}</h2>
        <Link to={`/recipes/${recipeID}?tab=lotes`} className="text-[13px] font-medium text-primary">Ver lotes →</Link>
      </div>
      <p className="mt-0.5 text-xs text-muted-foreground">{statusLabel(batch, r?.tasting.overall)}</p>
      <ol className="mt-3 flex flex-col gap-3">
        {steps.map((s) => (
          <li key={s.name} className="flex gap-3">
            <span className={`mt-1 size-2.5 shrink-0 rounded-full border-2 ${s.current ? "border-info bg-info" : s.done ? "border-foreground bg-foreground" : "border-ring"}`} />
            <div>
              <div className={s.done || s.current ? "font-medium" : "text-muted-foreground"}>{s.name}</div>
              <div className="text-xs text-muted-foreground">{s.detail}</div>
            </div>
          </li>
        ))}
      </ol>
    </section>
  );
}
