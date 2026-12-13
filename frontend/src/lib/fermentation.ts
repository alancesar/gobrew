import type { EventKind, EventState, FermentationReport, Reading } from "../api/types";
import type { UnitSystem } from "./format";
import { fromApiTemperature } from "./measure";

export const eventLabel: Record<EventKind, string> = {
  pitch: "Inoculação",
  krausen: "Krausen e blow-off",
  dry_hop: "Dry hop",
  diacetyl_rest: "Descanso de diacetil",
  cold_crash: "Cold crash",
};

/** The kinds a user adds by hand: the pitch comes from the brew day. */
export const plannableKinds: EventKind[] = ["krausen", "dry_hop", "diacetyl_rest", "cold_crash"];

export const statusLabel: Record<EventState["status"], string> = {
  pending: "Planejado",
  current: "Em andamento",
  done: "Concluído",
};

/** The days Dn of an event as "D7–D11", or "D0" for one day. Done days win over planned ones. */
export function dayRange(e: Pick<EventState, "start_day" | "end_day" | "started_day" | "ended_day">) {
  const start = e.started_day ?? e.start_day;
  const end = e.ended_day ?? e.end_day;

  return start === end ? `D${start}` : `D${start}–D${end}`;
}

export interface ChartPoint {
  day: number;
  /** Measured SG. */
  gravity?: number;
  /** Projected SG down to the final gravity. */
  projection?: number;
  /** Temperature in the display unit. */
  temperature?: number;
}

/** The readings and the projection on one series by day Dn, sorted. */
export function chartData(f: FermentationReport, units: UnitSystem): ChartPoint[] {
  const byDay = new Map<number, ChartPoint>();
  const at = (day: number) => {
    const point = byDay.get(day) ?? { day };
    byDay.set(day, point);

    return point;
  };

  for (const p of f.projection?.points ?? []) at(p.day).projection = p.gravity;

  for (const r of f.readings) {
    const point = at(r.day);
    point.gravity = r.sg;
    if (r.temperature_c !== undefined) point.temperature = fromApiTemperature(r.temperature_c, units);
  }

  return [...byDay.values()].sort((a, b) => a.day - b.day);
}

export interface Band {
  id: number;
  kind: EventKind;
  label: string;
  from: number;
  to: number;
}

/** The events drawn as bands behind the curve; the pitch is the curve's start. */
export function bands(events: EventState[]): Band[] {
  return events
    .filter((e) => e.kind !== "pitch")
    .map((e) => ({
      id: e.id,
      kind: e.kind,
      label: eventLabel[e.kind],
      from: e.started_day ?? e.start_day,
      to: e.ended_day ?? e.end_day,
    }));
}

/** The last reading of the list, the one "today" refers to. */
export const lastReading = (readings: Reading[]) =>
  readings.reduce<Reading | undefined>((best, r) => (!best || r.day >= best.day ? r : best), undefined);

/** The instrument of a reading: its unit tells it. */
export const instrument = (r: Pick<Reading, "gravity_unit">) =>
  r.gravity_unit === "brix" ? "Refratômetro" : "Densímetro";
