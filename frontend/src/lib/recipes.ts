import type { Batch, BatchStatus, Recipe } from "../api/types";
import { activeStatuses } from "./format";

export interface RecipeRow {
  recipe: Recipe;
  batches: Batch[];
  /** The latest batch created across every version of the recipe. */
  last?: Batch;
}

/**
 * Groups the batches under the recipes listed. A batch refers to the version
 * it brewed, so versionIDs gives, per recipe origin, the ids of all of them.
 */
export function buildRows(
  recipes: Recipe[],
  batches: Batch[],
  versionIDs: Map<number, number[]>,
): RecipeRow[] {
  return recipes.map((recipe) => {
    const ids = new Set(versionIDs.get(recipe.origin_id) ?? [recipe.id]);
    const own = batches.filter((b) => ids.has(b.recipe_id));
    const last = own.reduce<Batch | undefined>(
      (best, b) => (!best || b.id > best.id ? b : best),
      undefined,
    );

    return { recipe, batches: own, last };
  });
}

export function filterByStatus(rows: RecipeRow[], status: BatchStatus | "") {
  return status ? rows.filter((r) => r.last?.status === status) : rows;
}

export function summary(rows: RecipeRow[], allBatches: Batch[]) {
  const own = new Set(rows.flatMap((r) => r.batches.map((b) => b.id)));
  const mine = allBatches.filter((b) => own.has(b.id));

  return {
    recipes: rows.length,
    batches: mine.filter((b) => b.status !== "planned").length,
    active: rows.filter((r) => r.last && activeStatuses.includes(r.last.status)).length,
  };
}

/** Latest batch first; recipes without batches last, in their order. */
export function sortRecent(rows: RecipeRow[]) {
  return [...rows].sort((a, b) => (b.last?.id ?? 0) - (a.last?.id ?? 0));
}
