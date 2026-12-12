import type { Batch, BatchStatus, Recipe } from "../api/types";
import { activeStatuses, type UnitSystem } from "./format";
import { formatMass, formatVolume } from "./measure";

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

const list = (names: string[], max = 3) =>
  names.length > max ? `${names.slice(0, max).join(", ")} +${names.length - max}` : names.join(", ");

/** One line on the fermentables of a recipe: the names and the total weight. */
export function fermentablesSummary(recipe: Recipe, units: UnitSystem) {
  if (recipe.fermentables.length === 0) return "Nenhum fermentável ainda";

  const total = recipe.fermentables.reduce((sum, f) => sum + f.quantity_g, 0);

  return `${list(recipe.fermentables.map((f) => f.name))} · ${formatMass(total, units)}`;
}

/** One line on the hops of a recipe: the varieties, the additions and the total weight. */
export function hopsSummary(recipe: Recipe, units: UnitSystem) {
  if (recipe.hops.length === 0) return "Nenhum lúpulo ainda";

  const total = recipe.hops.reduce((sum, h) => sum + h.quantity_g, 0);
  const names = [...new Set(recipe.hops.map((h) => h.name))];

  return `${list(names, 2)} × ${recipe.hops.length} · ${formatMass(total, units)}`;
}

/** One line on the yeast of a recipe: its name and the mean attenuation. */
export function yeastSummary(recipe: Recipe) {
  const y = recipe.yeast;
  if (!y?.name) return "Nenhuma levedura ainda";

  const attenuation = Math.round(((y.attenuation_min + y.attenuation_max) / 2) * 100);

  return attenuation > 0 ? `${y.name} · ${attenuation} %` : y.name;
}

/** One line on the batch and the equipment: volume, efficiency and boil time. */
export function equipmentSummary(recipe: Recipe, units: UnitSystem) {
  const eq = recipe.equipment;
  const efficiency = Math.round(eq.efficiency * 100);

  return `${formatVolume(eq.batch_size_l, units)} · ${efficiency} % · ${eq.boil_time_min} min`;
}
