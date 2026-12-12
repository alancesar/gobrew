import { Link } from "react-router-dom";
import { Ellipsis } from "lucide-react";
import { colorLabel, formatABV, formatColor, formatGravity, formatIBU, statusDetail } from "../lib/format";
import type { RecipeRow } from "../lib/recipes";
import { useUnits } from "../lib/units";
import type { BatchReport } from "../api/types";
import { BeerSwatch } from "./BeerSwatch";
import { StatusBadge } from "./StatusBadge";

type Tastings = Map<number, BatchReport["tasting"] | undefined>;

const num = "text-right font-mono tabular-nums";

export function RecipeTable({ rows, tastings }: { rows: RecipeRow[]; tastings: Tastings }) {
  const { units } = useUnits();

  return (
    <div className="overflow-hidden rounded-lg border border-border">
      <table className="w-full border-collapse">
        <thead>
          <tr className="bg-muted text-xs text-muted-foreground">
            <th className="px-5 py-3 text-left font-medium">Receita</th>
            {["OG", "FG", "ABV", "IBU", colorLabel(units), "Lotes"].map((h) => (
              <th key={h} className="px-4 py-3 text-right font-medium">{h}</th>
            ))}
            <th className="px-5 py-3 text-left font-medium">Último lote</th>
            <th className="w-12" />
          </tr>
        </thead>
        <tbody>
          {rows.map(({ recipe, batches, last }) => {
            const s = recipe.stats;
            const tasting = last ? tastings.get(last.id) : undefined;

            return (
              <tr key={recipe.id} className="border-t border-border">
                <td className="px-5 py-3">
                  <div className="flex items-center gap-3">
                    <BeerSwatch hex={s?.color.hex} />
                    <div>
                      <div className="text-[15px] font-semibold"><Link to={`/recipes/${recipe.id}`} className="hover:underline">{recipe.name}</Link></div>
                      <div className="text-xs text-muted-foreground">
                        {recipe.style ? `${recipe.style.id} · ${recipe.style.name}` : "Sem estilo"}
                      </div>
                    </div>
                  </div>
                </td>
                <td className={`px-4 ${num}`}>{s ? formatGravity(s.og) : "–"}</td>
                <td className={`px-4 ${num}`}>{s ? formatGravity(s.fg) : "–"}</td>
                <td className={`px-4 ${num}`}>{s ? formatABV(s.abv) : "–"}</td>
                <td className={`px-4 ${num}`}>{s ? formatIBU(s.ibu) : "–"}</td>
                <td className={`px-4 ${num}`}>{s ? formatColor(s.color, units) : "–"}</td>
                <td className={`px-4 ${num}`}>{batches.length}</td>
                <td className="px-5 py-3">
                  {last ? (
                    <div className="flex flex-col items-start gap-1">
                      <StatusBadge batch={last} score={tasting?.overall} />
                      <span className="text-xs text-muted-foreground">
                        {statusDetail(last, tasting?.tasted_on)}
                      </span>
                    </div>
                  ) : (
                    <span className="text-xs text-muted-foreground">Sem lotes</span>
                  )}
                </td>
                <td className="px-3">
                  <button type="button" aria-label="Mais ações" disabled className="text-muted-foreground">
                    <Ellipsis className="size-4" />
                  </button>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
