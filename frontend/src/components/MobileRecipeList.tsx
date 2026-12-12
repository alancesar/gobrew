import { Link } from "react-router-dom";
import type { BatchReport } from "../api/types";
import { formatABV, formatIBU, formatScore } from "../lib/format";
import type { RecipeRow } from "../lib/recipes";
import { BeerSwatch } from "./BeerSwatch";

type Tastings = Map<number, BatchReport["tasting"] | undefined>;

const tone = {
  planned: "text-muted-foreground",
  brew_day: "text-primary",
  fermenting: "text-info",
  conditioning: "text-[#92400e]",
  completed: "text-success",
} as const;

function status({ last }: RecipeRow, score?: number | null) {
  if (!last) return "Sem lotes";

  switch (last.status) {
    case "planned":
      return "Planejado";
    case "brew_day":
      return "Brassagem hoje";
    case "fermenting":
      return "Fermentando";
    case "conditioning":
      return "Condicionando";
    case "completed":
      return score == null ? "Concluído" : `Nota ${formatScore(score)}`;
  }
}

/** The recipes as the compact rows of the mobile layout. */
export function MobileRecipeList({ rows, tastings }: { rows: RecipeRow[]; tastings: Tastings }) {
  return (
    <ul>
      {rows.map((row) => {
        const { recipe, last } = row;
        const s = recipe.stats;
        const score = last ? tastings.get(last.id)?.overall : undefined;

        return (
          <li
            key={recipe.id}
            className="flex items-center gap-3 border-b border-border py-3 last:border-b-0"
          >
            <BeerSwatch hex={s?.color.hex} size={28} />
            <div className="min-w-0 flex-1">
              <h3 className="truncate text-[15px] font-semibold leading-[18px]"><Link to={`/recipes/${recipe.id}`} className="hover:underline">{recipe.name}</Link></h3>
              <p className="truncate text-[13px] leading-4 text-muted-foreground">
                {recipe.style ? `${recipe.style.id} · ${recipe.style.name}` : "Sem estilo"}
              </p>
            </div>
            <div className="flex shrink-0 flex-col items-end gap-0.5">
              {s && (
                <span className="font-mono text-[13px] leading-4 tabular-nums">
                  {formatABV(s.abv)} · {formatIBU(s.ibu)}
                </span>
              )}
              <span className={`text-xs leading-4 ${last ? tone[last.status] : "text-muted-foreground"}`}>
                {status(row, score)}
              </span>
            </div>
          </li>
        );
      })}
    </ul>
  );
}
