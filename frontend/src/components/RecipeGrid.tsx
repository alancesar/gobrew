import { Link } from "react-router-dom";
import { colorLabel, formatABV, formatColor, formatGravity, formatIBU, statusDetail } from "../lib/format";
import type { RecipeRow } from "../lib/recipes";
import { useUnits } from "../lib/units";
import type { BatchReport } from "../api/types";
import { BeerSwatch } from "./BeerSwatch";
import { StatusBadge } from "./StatusBadge";

export function RecipeGrid({
  rows,
  tastings,
}: {
  rows: RecipeRow[];
  tastings: Map<number, BatchReport["tasting"] | undefined>;
}) {
  const { units } = useUnits();

  return (
    <div className="grid grid-cols-[repeat(auto-fill,minmax(280px,1fr))] gap-4">
      {rows.map(({ recipe, batches, last }) => {
        const s = recipe.stats;
        const tasting = last ? tastings.get(last.id) : undefined;

        return (
          <article key={recipe.id} className="flex flex-col gap-4 rounded-lg border border-border p-5">
            <div className="flex items-center gap-3">
              <BeerSwatch hex={s?.color.hex} size={44} />
              <div className="min-w-0">
                <h3 className="truncate text-[15px] font-semibold"><Link to={`/recipes/${recipe.id}`} className="hover:underline">{recipe.name}</Link></h3>
                <p className="text-xs text-muted-foreground">
                  {recipe.style ? `${recipe.style.id} · ${recipe.style.name}` : "Sem estilo"}
                </p>
              </div>
            </div>
            {s && (
              <dl className="grid grid-cols-3 gap-y-2 text-xs">
                {[
                  ["OG", formatGravity(s.og)],
                  ["FG", formatGravity(s.fg)],
                  ["ABV", formatABV(s.abv)],
                  ["IBU", formatIBU(s.ibu)],
                  [colorLabel(units), formatColor(s.color, units)],
                  ["Lotes", String(batches.length)],
                ].map(([k, v]) => (
                  <div key={k}>
                    <dt className="text-muted-foreground">{k}</dt>
                    <dd className="font-mono text-sm tabular-nums">{v}</dd>
                  </div>
                ))}
              </dl>
            )}
            <div className="mt-auto flex flex-col items-start gap-1 border-t border-border pt-3">
              {last ? (
                <>
                  <StatusBadge batch={last} score={tasting?.overall} />
                  <span className="text-xs text-muted-foreground">{statusDetail(last, tasting?.tasted_on)}</span>
                </>
              ) : (
                <span className="text-xs text-muted-foreground">Sem lotes</span>
              )}
            </div>
          </article>
        );
      })}
    </div>
  );
}
