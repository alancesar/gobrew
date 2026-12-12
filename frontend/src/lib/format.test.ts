import { describe, expect, it } from "vitest";
import type { Batch } from "../api/types";
import { colorLabel, formatABV, formatColor, formatDay, formatGravity, statusDetail, statusLabel } from "./format";

const batch = (b: Partial<Batch>): Batch => ({
  id: 1, recipe_id: 1, number: 7, status: "planned", ...b,
});

describe("format", () => {
  it("formats numbers in pt-BR", () => {
    expect(formatGravity(1.049)).toBe("1,049");
    expect(formatABV(0.0514)).toBe("5,1 %");
  });

  it("shows EBC in metric and SRM in imperial", () => {
    const c = { srm: 8, ebc: 15.8, hex: "#000" };
    expect(formatColor(c, "metric")).toBe("15,8");
    expect(formatColor(c, "imperial")).toBe("8,0");
    expect(colorLabel("imperial")).toBe("SRM");
  });

  it("formats a day", () => {
    expect(formatDay("2025-11-28")).toBe("28 nov");
  });

  it("labels the status of a batch", () => {
    expect(statusLabel(batch({ status: "fermenting", day: 5 }))).toBe("Fermentando · D5");
    expect(statusLabel(batch({ status: "completed" }), 4.2)).toBe("Concluído · nota 4,2");
    expect(statusLabel(batch({ status: "completed" }))).toBe("Concluído");
  });

  it("describes the last batch", () => {
    expect(statusDetail(batch({ status: "fermenting", brewed_on: "2025-11-28" }))).toBe("#07 · brassado em 28 nov");
    expect(statusDetail(batch({ planned_on: "2025-12-14" }))).toBe("Brassagem marcada para 14 dez");
    expect(statusDetail(batch({ status: "completed" }), "2025-10-14")).toBe("#07 · degustado em 14 out");
  });
});
