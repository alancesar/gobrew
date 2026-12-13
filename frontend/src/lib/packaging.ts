import type { Sugar, Tasting } from "../api/types";
import { formatDay, type UnitSystem } from "./format";
import { parseDecimal } from "./measure";

export const sugarLabel: Record<Sugar, string> = {
  sucrose: "Sacarose",
  dextrose: "Dextrose",
};

export const sugarName: Record<Sugar, string> = { sucrose: "sacarose", dextrose: "dextrose" };

export const conditioningStatus = {
  pending: "pendente",
  current: "em andamento",
  done: "concluído",
} as const;

/** The five criteria of a tasting, in the order they are scored. */
export const scoreCriteria = [
  { key: "appearance", label: "Aparência" },
  { key: "aroma", label: "Aroma" },
  { key: "flavor", label: "Sabor" },
  { key: "body", label: "Corpo" },
  { key: "carbonation", label: "Carbonatação" },
] as const satisfies readonly { key: keyof Tasting; label: string }[];

/** "2026-12-12" as "12 dez 2026". */
export const formatDate = (date: string) => `${formatDay(date)} ${date.slice(0, 4)}`;

/** Days as "5 dias", "1 dia" or, from two weeks on, "3 semanas". */
export function formatSpan(days: number) {
  if (days >= 14) return `${Math.round(days / 7)} semanas`;

  return days === 1 ? "1 dia" : `${days} dias`;
}

/** Gravity points over 1.000: 1.051 is 51. */
export const gravityPoints = (sg: number) => Math.round((sg - 1) * 1000);

/** A text field read as a number; undefined when blank, NaN when not a number. */
export function optionalNumber(text: string) {
  return text.trim() === "" ? undefined : parseDecimal(text);
}

/** A number as it is typed in a pt-BR field: "0,83". */
export const fieldText = (n: number | null | undefined, digits: number) =>
  n === null || n === undefined ? "" : String(Number(n.toFixed(digits))).replace(".", ",");

const ML_PER_FLUID_OUNCE = 29.5735;

/** Bottle sizes are typed in ml, or fluid ounces when imperial. */
export const bottleUnit = (units: UnitSystem) => (units === "imperial" ? "fl oz" : "ml");

export const toApiBottleSize = (value: number, units: UnitSystem) =>
  (units === "imperial" ? value * ML_PER_FLUID_OUNCE : value) / 1000;

export const fromApiBottleSize = (liters: number, units: UnitSystem) =>
  (liters * 1000) / (units === "imperial" ? ML_PER_FLUID_OUNCE : 1);

/** A bottle size as "600 ml" or "20 fl oz". */
export const formatBottleSize = (liters: number, units: UnitSystem) =>
  `${new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 1 }).format(fromApiBottleSize(liters, units))} ${bottleUnit(units)}`;
