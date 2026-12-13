import type { Range, Verdict } from "../api/types";
import type { UnitSystem } from "./format";

const nf = (digits: number) =>
  new Intl.NumberFormat("pt-BR", {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  });

const GRAMS_PER_OUNCE = 28.349523125;
const LITERS_PER_GALLON = 3.785411784;
const PSI_PER_BAR = 14.5037738;
const FEET_PER_METER = 3.280839895;

/** Grams as "4,50 kg" / "20 g", or in pounds and ounces when imperial. */
export function formatMass(grams: number, units: UnitSystem) {
  if (units === "imperial") {
    const oz = grams / GRAMS_PER_OUNCE;
    return oz >= 16 ? `${nf(2).format(oz / 16)} lb` : `${nf(1).format(oz)} oz`;
  }

  return grams >= 1000 ? `${nf(2).format(grams / 1000)} kg` : `${nf(0).format(grams)} g`;
}

/** Liters as "23,0 L", or US gallons when imperial. */
export function formatVolume(liters: number, units: UnitSystem) {
  return units === "imperial"
    ? `${nf(2).format(liters / LITERS_PER_GALLON)} gal`
    : `${nf(1).format(liters)} L`;
}

/** °C as "19 °C", or °F when imperial. */
export function formatTemperature(celsius: number, units: UnitSystem) {
  return units === "imperial"
    ? `${nf(0).format((celsius * 9) / 5 + 32)} °F`
    : `${nf(0).format(celsius)} °C`;
}

/** Mass fields are in grams, or ounces when imperial. */
export function toApiMass(value: number, units: UnitSystem) {
  return units === "imperial" ? value * GRAMS_PER_OUNCE : value;
}

export const massUnit = (units: UnitSystem) => (units === "imperial" ? "oz" : "g");

/** The value a field in the display unit holds, in the API unit. */
export function toApiVolume(value: number, units: UnitSystem) {
  return units === "imperial" ? value * LITERS_PER_GALLON : value;
}

export function fromApiVolume(liters: number, units: UnitSystem) {
  return units === "imperial" ? liters / LITERS_PER_GALLON : liters;
}

/** The value of a field in the display temperature unit, in °C. */
export function toApiTemperature(value: number, units: UnitSystem) {
  return units === "imperial" ? ((value - 32) * 5) / 9 : value;
}

export function fromApiTemperature(celsius: number, units: UnitSystem) {
  return units === "imperial" ? (celsius * 9) / 5 + 32 : celsius;
}

/** Pressure fields are in bar, or psi when imperial. */
export function toApiPressure(value: number, units: UnitSystem) {
  return units === "imperial" ? value / PSI_PER_BAR : value;
}

export function fromApiPressure(bar: number, units: UnitSystem) {
  return units === "imperial" ? bar * PSI_PER_BAR : bar;
}

/** Elevation fields are in meters, or feet when imperial. */
export function toApiElevation(value: number, units: UnitSystem) {
  return units === "imperial" ? value / FEET_PER_METER : value;
}

export function fromApiElevation(meters: number, units: UnitSystem) {
  return units === "imperial" ? meters * FEET_PER_METER : meters;
}

export const pressureUnit = (units: UnitSystem) => (units === "imperial" ? "psi" : "bar");

export const elevationUnit = (units: UnitSystem) => (units === "imperial" ? "ft" : "m");

export const temperatureUnit = (units: UnitSystem) => (units === "imperial" ? "°F" : "°C");

export const volumeUnit = (units: UnitSystem) => (units === "imperial" ? "gal" : "L");

/** Cents as "R$ 186,40". */
export const formatMoney = (cents: number) =>
  new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" }).format(cents / 100);

/** Parses a pt-BR decimal ("186,40") or a plain one; NaN when not a number. */
export function parseDecimal(text: string) {
  const clean = text.trim().replace(/\./g, "").replace(",", ".");
  return clean === "" ? NaN : Number(clean);
}

/**
 * Where value sits on a ruler that shows the style range in its middle third:
 * 0 is the low end of the ruler, 1 the high end. The ruler spans one range
 * width on each side of the range.
 */
export function rulerPosition(value: number, range: Range) {
  const width = range.max - range.min;
  if (width <= 0) return 0.5;

  const pos = (value - (range.min - width)) / (width * 3);

  return Math.min(1, Math.max(0, pos));
}

/** The ruler band that is the style range, as fractions of the ruler. */
export const rulerBand = { start: 1 / 3, end: 2 / 3 } as const;

export const verdictLabel: Record<Verdict, string> = {
  within: "no estilo",
  below: "abaixo",
  above: "acima",
  unknown: "",
};

/** The BU:GU ratio on the malty ↔ hoppy scale: 0.3 is malty, 1.2 is hoppy. */
export function buguPosition(ratio: number) {
  return Math.min(1, Math.max(0, (ratio - 0.3) / 0.9));
}

/** "Maltada", "Equilibrada" or "Lupulada" for a BU:GU ratio. */
export function buguLabel(ratio: number) {
  if (ratio < 0.5) return "maltada";
  if (ratio <= 0.8) return "equilibrada";
  return "lupulada";
}

/** The default wort correction factor of a refractometer. */
export const defaultWCF = 1.04;

/** The SG of an unfermented wort read in °Bx: the reading ÷ WCF, then Brix to SG. */
export function sgFromBrix(brix: number, wcf = defaultWCF) {
  const b = brix / wcf;

  return 1 + b / (258.6 - (b / 258.2) * 227.1);
}
