import { describe, expect, it } from "vitest";
import type { BoilAddition, BrewReport, Recipe } from "../api/types";
import { boilMark, boilRows, currentStep, elapsedSeconds, hopPurpose, nextRow, nextStep, onTarget, pendingGroups } from "./brewDay";
import { formatBrewTime, formatTimer } from "./format";

const recipe = {
  equipment: { boil_time_min: 60 },
  hops: [
    { name: "Magnum", quantity_g: 20 },
    { name: "Cascade", quantity_g: 25 },
  ],
  misc: [{ name: "Whirlfloc", amount: 1, unit: "item" }],
} as unknown as Recipe;

describe("brewDay", () => {
  it("counts a step from its start without the time paused", () => {
    const start = "2025-11-28T10:00:00Z";
    const now = Date.parse("2025-11-28T10:32:00Z");

    expect(elapsedSeconds(start, now)).toBe(1920);
    expect(elapsedSeconds(start, now, 120_000)).toBe(1800);
    expect(elapsedSeconds(undefined, now)).toBe(0);
  });

  it("places an addition on the boil timer from the boil time left", () => {
    expect(boilMark(60, 60)).toBe(0);
    expect(boilMark(60, 15)).toBe(45 * 60);
  });

  it("names what a hop is for", () => {
    expect([60, 15, 5, 0].map(hopPurpose)).toEqual(["amargor", "sabor", "aroma", "whirlpool"]);
  });

  it("labels the boil rows and finds the next one", () => {
    const boil: BoilAddition[] = [
      { ingredient: "hop", index: 0, minute: 60, added_at: "2025-11-28T10:15:00Z" },
      { ingredient: "hop", index: 1, minute: 15 },
      { ingredient: "misc", index: 0, minute: 10 },
    ];
    const rows = boilRows(boil, recipe, "metric");

    expect(rows.map((r) => r.label)).toEqual(["Magnum · 20 g · amargor", "Cascade · 25 g · sabor", "Whirlfloc · 1 item"]);
    expect(nextRow(rows)?.key).toBe("hop-1");
    expect(rows[1].mark).toBe(45 * 60);
  });

  it("finds the current and the next step", () => {
    const steps = [
      { stage: "preparation", status: "done" as const },
      { stage: "milling", status: "current" as const },
      { stage: "mash", status: "pending" as const },
    ];

    expect(currentStep(steps)?.stage).toBe("milling");
    expect(nextStep(steps)?.stage).toBe("mash");
  });

  it("tells a value on target", () => {
    expect(onTarget({ planned: 1.041, actual: 1.042 }, 0.003)).toBe(true);
    expect(onTarget({ planned: 1.041, actual: 1.05 }, 0.003)).toBe(false);
    expect(onTarget({ planned: 1.041, actual: null }, 0.003)).toBe(false);
  });

  it("groups what is left to record by step", () => {
    const brew = { steps: [], elapsed_seconds: 0, pending: ["post_boil", "original", "fermenter"], pitch: null } as BrewReport;

    expect(pendingGroups(brew)).toEqual([
      { step: 5, text: "Volume pós-fervura" },
      { step: 6, strong: "OG real", text: ", volume no fermentador" },
      { step: 7, text: "Levedura, quantidade, geração, hidratação e hora do pitch" },
    ]);
    expect(pendingGroups({ ...brew, pending: [], pitch: { id: 1, kind: "pitch", start_day: 0, end_day: 0, description: "" } })).toEqual([]);
  });

  it("formats the timer and the brew time", () => {
    expect(formatTimer(1920)).toBe("32:00");
    expect(formatBrewTime(11100)).toBe("3h05");
    expect(formatBrewTime(1920)).toBe("32 min");
  });
});
