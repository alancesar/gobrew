import { Link } from "react-router-dom";
import type { Batch, BatchReport, Recipe } from "../api/types";
import { activeDetail, pillLabel } from "../lib/format";

interface Active {
  recipe: Recipe;
  batch: Batch;
}

const pill: Record<Batch["status"], string> = {
  planned: "bg-muted text-foreground",
  brew_day: "bg-primary text-sidebar",
  fermenting: "bg-info-soft text-info",
  conditioning: "bg-primary-soft text-primary",
  completed: "bg-success-soft text-success",
};

/** The batches in progress, a row of cards that scrolls sideways. */
export function ActiveBatchCards({
  active,
  reports,
}: {
  active: Active[];
  reports: Map<number, BatchReport | undefined>;
}) {
  if (active.length === 0) return null;

  return (
    <section aria-label="Em andamento" className="-mx-5 flex flex-col gap-2.5 pb-5">
      <h2 className="px-5 text-[11px] font-medium uppercase leading-[14px] tracking-[0.06em] text-muted-foreground">
        Em andamento
      </h2>
      <div className="flex gap-2.5 overflow-x-auto px-5">
        {active.map(({ recipe, batch }) => {
          const dark = batch.status === "brew_day";
          const detail = activeDetail(batch, reports.get(batch.id));

          return (
            <article
              key={batch.id}
              className={`flex w-[168px] shrink-0 flex-col gap-2.5 rounded-lg p-3.5 ${
                dark ? "bg-foreground" : "border border-border"
              }`}
            >
              <div className="flex items-center justify-between">
                <span
                  aria-hidden
                  className="relative block h-7 w-[22px] shrink-0 overflow-hidden rounded-b-sm rounded-t-[3px]"
                  style={{ backgroundColor: recipe.stats?.color.hex ?? "#E7E5E4" }}
                >
                  <span className="absolute inset-x-0 top-0 h-1 bg-[#fff7e6]" />
                </span>
                <span className={`rounded-full px-2 py-0.5 text-[11px] font-medium leading-[14px] ${pill[batch.status]}`}>
                  {pillLabel(batch)}
                </span>
              </div>
              <div className="flex flex-col gap-0.5">
                <h3 className={`truncate text-[15px] font-semibold leading-[18px] ${dark ? "text-sidebar" : ""}`}>
                  <Link to={`/recipes/${recipe.id}`} className="hover:underline">{recipe.name}</Link>
                </h3>
                {detail && (
                  <p className={`text-xs leading-4 ${dark ? "text-ring" : "text-muted-foreground"}`}>{detail}</p>
                )}
              </div>
            </article>
          );
        })}
      </div>
    </section>
  );
}
