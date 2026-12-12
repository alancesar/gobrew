import type { Batch, BatchStatus } from "../api/types";

export type UnitSystem = "metric" | "imperial";

const nf = (digits: number) =>
  new Intl.NumberFormat("pt-BR", {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  });

const gravity = nf(3);
const one = nf(1);
const zero = nf(0);

export const formatGravity = (sg: number) => gravity.format(sg);
/** ABV given as a fraction (0.051), shown as "5,1 %". */
export const formatABV = (abv: number) => `${one.format(abv * 100)} %`;
export const formatIBU = (ibu: number) => zero.format(ibu);

/** Color as EBC in the metric system and SRM in the imperial one. */
export function formatColor(
  color: { srm: number; ebc: number },
  units: UnitSystem,
) {
  return one.format(units === "metric" ? color.ebc : color.srm);
}

export const colorLabel = (units: UnitSystem) =>
  units === "metric" ? "EBC" : "SRM";

export const formatScore = (score: number) => one.format(score);

const months = [
  "jan", "fev", "mar", "abr", "mai", "jun",
  "jul", "ago", "set", "out", "nov", "dez",
];

/** "2025-11-28" as "28 nov". */
export function formatDay(date: string) {
  const [, month, day] = date.split("-").map(Number);
  return `${day} ${months[month - 1]}`;
}

export function statusLabel(b: Batch, score?: number | null) {
  switch (b.status) {
    case "planned":
      return "Planejado";
    case "brew_day":
      return "Brassagem hoje";
    case "fermenting":
      return b.day === undefined ? "Fermentando" : `Fermentando · D${b.day}`;
    case "conditioning":
      return "Condicionando";
    case "completed":
      return score == null ? "Concluído" : `Concluído · nota ${formatScore(score)}`;
  }
}

/** The sub-line under the badge: what happened last in the batch. */
export function statusDetail(b: Batch, tastedOn?: string) {
  const n = String(b.number).padStart(2, "0");
  switch (b.status) {
    case "planned":
      return b.planned_on
        ? `Brassagem marcada para ${formatDay(b.planned_on)}`
        : "Sem data marcada";
    case "brew_day":
      return `#${n} · mostura em andamento`;
    case "fermenting":
      return b.brewed_on
        ? `#${n} · brassado em ${formatDay(b.brewed_on)}`
        : `#${n}`;
    case "conditioning":
      return b.packaged_on
        ? `#${n} · envasado em ${formatDay(b.packaged_on)}`
        : `#${n}`;
    case "completed": {
      const day = tastedOn ?? b.completed_on;
      return day ? `#${n} · degustado em ${formatDay(day)}` : `#${n}`;
    }
  }
}

export const activeStatuses: BatchStatus[] = [
  "brew_day",
  "fermenting",
  "conditioning",
];
