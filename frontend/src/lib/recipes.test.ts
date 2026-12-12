import { describe, expect, it } from "vitest";
import type { Batch, Recipe } from "../api/types";
import { buildRows, equipmentSummary, fermentablesSummary, filterByStatus, hopsSummary, sortRecent, summary, yeastSummary } from "./recipes";

const recipe = (id: number, origin: number, version = 1): Recipe => ({
  id, origin_id: origin, version, name: `r${id}`,
}) as Recipe;
const batch = (id: number, recipe_id: number, status: Batch["status"] = "completed"): Batch => ({
  id, recipe_id, number: 1, status,
});

describe("recipes", () => {
  it("counts batches across the versions of a recipe", () => {
    const rows = buildRows(
      [recipe(2, 1, 2), recipe(3, 3)],
      [batch(10, 1), batch(11, 2, "fermenting"), batch(12, 3)],
      new Map([[1, [1, 2]]]),
    );

    expect(rows[0].batches).toHaveLength(2);
    expect(rows[0].last?.id).toBe(11);
    expect(rows[1].batches).toHaveLength(1);
  });

  it("filters by the status of the last batch", () => {
    const rows = buildRows(
      [recipe(1, 1), recipe(2, 2)],
      [batch(1, 1, "planned"), batch(2, 2, "fermenting")],
      new Map(),
    );

    expect(filterByStatus(rows, "fermenting").map((r) => r.recipe.id)).toEqual([2]);
    expect(filterByStatus(rows, "")).toHaveLength(2);
  });

  it("summarizes recipes, brewed batches and recipes in progress", () => {
    const batches = [batch(1, 1), batch(2, 1, "planned"), batch(3, 1, "fermenting")];
    expect(summary(buildRows([recipe(1, 1)], batches, new Map()), batches)).toEqual({
      recipes: 1, batches: 2, active: 1,
    });
  });
});

describe("sortRecent", () => {
  it("puts the latest batch first and recipes without batches last", () => {
    const rows = buildRows(
      [recipe(1, 1), recipe(2, 2), recipe(3, 3)],
      [batch(5, 1), batch(9, 3)],
      new Map(),
    );

    expect(sortRecent(rows).map((r) => r.recipe.id)).toEqual([3, 1, 2]);
  });
});

describe("section summaries", () => {
  const full = {
    fermentables: [{ name: "Pale Ale", quantity_g: 4000 }, { name: "Crystal 40", quantity_g: 500 }, { name: "Carahell", quantity_g: 650 }, { name: "Trigo", quantity_g: 100 }],
    hops: [{ name: "Magnum", quantity_g: 20 }, { name: "Cascade", quantity_g: 50 }, { name: "Cascade", quantity_g: 55 }],
    yeast: { name: "SafAle US-05", attenuation_min: 0.76, attenuation_max: 0.78 },
    equipment: { batch_size_l: 23, efficiency: 0.72, boil_time_min: 60 },
  } as unknown as Recipe;

  it("names the first items and counts the rest", () => {
    expect(fermentablesSummary(full, "metric")).toBe("Pale Ale, Crystal 40, Carahell +1 · 5,25 kg");
    expect(hopsSummary(full, "metric")).toBe("Magnum, Cascade × 3 · 125 g");
  });

  it("gives the yeast and the equipment on a line", () => {
    expect(yeastSummary(full)).toBe("SafAle US-05 · 77 %");
    expect(equipmentSummary(full, "metric")).toBe("23,0 L · 72 % · 60 min");
  });

  it("says so when there is nothing yet", () => {
    const empty = { fermentables: [], hops: [], yeast: { name: "" } } as unknown as Recipe;

    expect(fermentablesSummary(empty, "metric")).toBe("Nenhum fermentável ainda");
    expect(hopsSummary(empty, "metric")).toBe("Nenhum lúpulo ainda");
    expect(yeastSummary(empty)).toBe("Nenhuma levedura ainda");
  });
});
