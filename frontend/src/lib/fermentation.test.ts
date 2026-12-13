import { describe, expect, it } from "vitest";
import type { EventState, FermentationReport, Reading } from "../api/types";
import { bands, chartData, dayRange, instrument, lastReading } from "./fermentation";

const reading = (day: number, sg: number, temperature_c?: number): Reading => ({
  id: day + 1,
  stage: "fermentation",
  taken_at: "2025-11-28T10:00:00Z",
  description: "",
  gravity: sg,
  gravity_unit: "sg",
  temperature_c,
  day,
  sg,
});

const event = (id: number, kind: EventState["kind"], start: number, end: number, extra: Partial<EventState> = {}): EventState => ({
  id,
  kind,
  start_day: start,
  end_day: end,
  description: "",
  status: "pending",
  started_day: null,
  ended_day: null,
  ...extra,
});

const report = {
  readings: [reading(0, 1.051, 18), reading(2, 1.023, 19)],
  projection: { final_gravity: 1.012, points: [{ day: 0, gravity: 1.051 }, { day: 1, gravity: 1.035 }, { day: 2, gravity: 1.025 }] },
} as unknown as FermentationReport;

describe("fermentation", () => {
  it("merges readings and projection by day", () => {
    expect(chartData(report, "metric")).toEqual([
      { day: 0, projection: 1.051, gravity: 1.051, temperature: 18 },
      { day: 1, projection: 1.035 },
      { day: 2, projection: 1.025, gravity: 1.023, temperature: 19 },
    ]);
  });

  it("shows the temperature in °F when imperial", () => {
    expect(chartData(report, "imperial")[0].temperature).toBeCloseTo(64.4, 1);
  });

  it("works without a projection", () => {
    expect(chartData({ ...report, projection: null }, "metric").map((p) => p.day)).toEqual([0, 2]);
  });

  it("draws the events but the pitch as bands, with done days over planned ones", () => {
    expect(
      bands([
        event(1, "pitch", 0, 0),
        event(2, "dry_hop", 7, 11, { started_day: 8, ended_day: null }),
        event(3, "cold_crash", 11, 13),
      ]),
    ).toEqual([
      { id: 2, kind: "dry_hop", label: "Dry hop", from: 8, to: 11 },
      { id: 3, kind: "cold_crash", label: "Cold crash", from: 11, to: 13 },
    ]);
  });

  it("writes the day range of an event", () => {
    expect(dayRange({ start_day: 0, end_day: 0, started_day: null, ended_day: null })).toBe("D0");
    expect(dayRange({ start_day: 7, end_day: 11, started_day: null, ended_day: null })).toBe("D7–D11");
    expect(dayRange({ start_day: 7, end_day: 11, started_day: 8, ended_day: 10 })).toBe("D8–D10");
  });

  it("finds the last reading and names the instrument", () => {
    expect(lastReading(report.readings)?.day).toBe(2);
    expect(lastReading([])).toBeUndefined();
    expect(instrument({ gravity_unit: "brix" })).toBe("Refratômetro");
    expect(instrument({ gravity_unit: "sg" })).toBe("Densímetro");
  });
});
