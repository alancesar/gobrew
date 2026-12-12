import type { BoilAddition, BrewReport, Measurement, PlannedActual, Recipe, StepState } from "../api/types";
import { brewStages, type UnitSystem } from "./format";
import { formatMass } from "./measure";

/** What each brew-day step is about, under its name in the step list. */
export const stageHint: Record<string, string> = {
  preparation: "Água, sais, sanitização",
  milling: "Moagem do malte",
  mash: "Mostura e temperaturas",
  lautering: "Lavagem e recirculação",
  boil: "Fervura e lúpulos",
  chilling: "Resfriamento do mosto",
  pitching: "Transferência e levedura",
};

/** The step being done: started and not completed. */
export const currentStep = (steps: StepState[]) => steps.find((s) => s.status === "current");

/** The first step not started. */
export const nextStep = (steps: StepState[]) => steps.find((s) => s.status === "pending");

/**
 * Seconds a step has been running at now (ms): from its start, without the
 * time paused (ms). The pause is kept by the app only.
 */
export function elapsedSeconds(startedAt: string | undefined, now: number, pausedMs = 0) {
  if (!startedAt) return 0;

  return Math.max(0, Math.floor((now - Date.parse(startedAt) - pausedMs) / 1000));
}

/** Where a boil addition sits on the boil timer, in seconds. */
export const boilMark = (boilMinutes: number, minute: number) => Math.max(0, boilMinutes - minute) * 60;

/** What a boil hop is for, by the boil time left when it goes in. */
export function hopPurpose(minute: number) {
  if (minute >= 30) return "amargor";
  if (minute >= 10) return "sabor";
  if (minute > 0) return "aroma";

  return "whirlpool";
}

export interface BoilRow {
  key: string;
  kind: "hop" | "misc";
  index: number;
  minute: number;
  /** Seconds on the boil timer at which it goes in. */
  mark: number;
  label: string;
  addedAt?: string;
}

/** The boil additions with the label the recipe gives each, latest boil time first. */
export function boilRows(boil: BoilAddition[], recipe: Recipe, units: UnitSystem): BoilRow[] {
  return boil.map((a) => {
    const mark = boilMark(recipe.equipment.boil_time_min, a.minute);

    if (a.ingredient === "hop") {
      const hop = recipe.hops[a.index];
      const label = hop
        ? `${hop.name} · ${formatMass(hop.quantity_g, units)} · ${hopPurpose(a.minute)}`
        : a.ingredient;

      return { key: `hop-${a.index}`, kind: "hop", index: a.index, minute: a.minute, mark, label, addedAt: a.added_at || undefined };
    }

    const misc = recipe.misc[a.index];
    const label = misc ? `${misc.name} · ${misc.amount} ${misc.unit}` : a.ingredient;

    return { key: `misc-${a.index}`, kind: "misc", index: a.index, minute: a.minute, mark, label, addedAt: a.added_at || undefined };
  });
}

/** The first row not added yet. */
export const nextRow = (rows: BoilRow[]) => rows.find((r) => !r.addedAt);

/** Whether the actual value is close enough to the plan to be shown as on target. */
export function onTarget(c: PlannedActual | undefined, tolerance: number) {
  return c?.actual != null && Math.abs(c.actual - c.planned) <= tolerance;
}

/** Tolerances: 3 gravity points and 3% of the planned volume. */
export const gravityTolerance = 0.003;
export const volumeTolerance = (planned: number) => planned * 0.03;

/** The measurements of the brew day, by time. */
export function brewMeasurements(list: Measurement[]) {
  return list
    .filter((m) => (brewStages as readonly string[]).includes(m.stage))
    .sort((a, b) => Date.parse(a.taken_at) - Date.parse(b.taken_at));
}

export interface PendingGroup {
  step: number;
  text: string;
  /** The words shown in bold. */
  strong?: string;
}

/** What is still to be recorded, by the step it belongs to. */
export function pendingGroups(brew: BrewReport): PendingGroup[] {
  const pending = brew.pending ?? [];
  const groups: PendingGroup[] = [];

  if (pending.includes("pre_boil")) groups.push({ step: 4, text: "Volume e gravidade pré-fervura" });
  if (pending.includes("post_boil")) groups.push({ step: 5, text: "Volume pós-fervura" });

  const og = pending.includes("original");
  const fermenter = pending.includes("fermenter");
  if (og) {
    groups.push({ step: 6, strong: "OG real", text: fermenter ? ", volume no fermentador" : "" });
  } else if (fermenter) {
    groups.push({ step: 6, text: "Volume no fermentador" });
  }

  if (!brew.pitch) groups.push({ step: 7, text: "Levedura, quantidade, geração, hidratação e hora do pitch" });

  return groups;
}
