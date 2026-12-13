import { describe, expect, it } from "vitest";
import type { Batch, BatchReport } from "../api/types";
import {
  activeDetail, colorLabel, formatABV, formatColor, formatDay, formatElapsed, formatGravity,
  formatPercentRange, pillLabel, stageLabel, statusDetail, statusLabel,
} from "./format";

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

describe("active batches", () => {
  const active = (over: Partial<Batch>) => batch({ status: "brew_day", ...over });

  it("formats the elapsed time", () => {
    expect(formatElapsed(32 * 60)).toBe("32 min");
    expect(formatElapsed(130 * 60)).toBe("2 h 10");
    expect(formatElapsed(120 * 60)).toBe("2 h");
  });

  it("labels the stage", () => {
    expect(stageLabel("boil")).toBe("Fervura");
    expect(stageLabel("unknown")).toBe("unknown");
  });

  it("gives the pill of a batch", () => {
    expect(pillLabel(active({ status: "fermenting", day: 5 }))).toBe("D5");
    expect(pillLabel(active({}))).toBe("Brassagem");
  });

  it("describes a batch on its brew day by the current step", () => {
    const report = {
      brew: { steps: [{ stage: "mash", status: "done" }, { stage: "boil", status: "current" }], elapsed_seconds: 7800 },
      tasting: { overall: null },
    } as BatchReport;
    expect(activeDetail(active({}), report)).toBe("Fervura · 2 h 10");
    expect(activeDetail(active({}), undefined)).toBeUndefined();
  });

  it("describes a fermenting batch by its gravity and temperature", () => {
    const report = { fermentation: { gravity: 1.014, temperature_c: 19.2 }, tasting: { overall: null } } as BatchReport;
    expect(activeDetail(active({ status: "fermenting" }), report)).toBe("1,014 · 19 °C");
  });
});

describe("formatPercentRange", () => {
  it("shows one value when both ends agree, else a range with one percent sign", () => {
    expect(formatPercentRange({ min: 0.725, max: 0.725 })).toBe("72,5 %");
    expect(formatPercentRange({ min: 0.049, max: 0.089 })).toBe("4,9–8,9 %");
  });
});
