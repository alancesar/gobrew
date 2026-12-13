import type { ColorRequest, EfficiencyRequest, GristItem, IbuRequest } from "../api/client";
import type { UnitSystem } from "./format";
import { parseDecimal, toApiElevation, toApiMass, toApiVolume } from "./measure";

/** A fermentable row of a form, as typed. */
export interface GristRow {
  category: string;
  quantity: string;
  lovibond: string;
  ppg: string;
  late: boolean;
}

/** A hop row of a form, as typed. */
export interface HopRow {
  quantity: string;
  alpha: string;
  form: string;
  application: string;
  duration: string;
}

export const emptyGrist = (): GristRow => ({ category: "Grain", quantity: "", lovibond: "", ppg: "", late: false });

export const emptyHop = (): HopRow => ({ quantity: "", alpha: "", form: "pellet", application: "boil", duration: "60" });

/** The number in text, or undefined when it is empty or not a number. */
export function num(text: string) {
  const n = parseDecimal(text);

  return Number.isFinite(n) ? n : undefined;
}

/** The grist of a form in API units, or undefined while a row is incomplete. */
export function gristItems(rows: GristRow[], units: UnitSystem): GristItem[] | undefined {
  const items: GristItem[] = [];

  for (const r of rows) {
    const quantity = num(r.quantity);
    const lovibond = num(r.lovibond);
    const ppg = num(r.ppg);
    if (quantity === undefined || lovibond === undefined || ppg === undefined) return undefined;
    items.push({ category: r.category, quantity_g: toApiMass(quantity, units), color_lovibond: lovibond, ppg, late_addition: r.late });
  }

  return items.length > 0 ? items : undefined;
}

export function colorRequest(batch: string, rows: GristRow[], units: UnitSystem): ColorRequest | undefined {
  const size = num(batch);
  const fermentables = gristItems(rows, units);

  return size === undefined || !fermentables ? undefined : { batch_size_l: toApiVolume(size, units), fermentables };
}

export function efficiencyRequest(
  gravity: string,
  volume: string,
  preBoil: boolean,
  rows: GristRow[],
  units: UnitSystem,
): EfficiencyRequest | undefined {
  const sg = num(gravity);
  const liters = num(volume);
  const fermentables = gristItems(rows, units);

  return sg === undefined || liters === undefined || !fermentables
    ? undefined
    : { measured_gravity: sg, volume_l: toApiVolume(liters, units), pre_boil: preBoil, fermentables };
}

/** The hop schedule of a form in API units; alpha is typed in percent. */
export function ibuRequest(
  method: string,
  gravity: string,
  boilVolume: string,
  batchSize: string,
  elevation: string,
  rows: HopRow[],
  units: UnitSystem,
): IbuRequest | undefined {
  const sg = num(gravity);
  const wort = num(boilVolume);
  const batch = num(batchSize);
  const meters = elevation.trim() === "" ? 0 : num(elevation);
  if (sg === undefined || wort === undefined || batch === undefined || meters === undefined) return undefined;

  const hops: IbuRequest["hops"] = [];
  for (const r of rows) {
    const quantity = num(r.quantity);
    const alpha = num(r.alpha);
    const duration = num(r.duration);
    if (quantity === undefined || alpha === undefined || duration === undefined) return undefined;
    hops.push({
      quantity_g: toApiMass(quantity, units),
      alpha_acids: alpha / 100,
      form: r.form,
      application: r.application,
      duration,
    });
  }
  if (hops.length === 0) return undefined;

  return {
    method,
    wort_gravity: sg,
    wort_volume_l: toApiVolume(wort, units),
    batch_size_l: toApiVolume(batch, units),
    elevation_m: toApiElevation(meters, units),
    hops,
  };
}
