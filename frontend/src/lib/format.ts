import type { Batch, BatchReport, BatchStatus } from "../api/types";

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
/** A range of fractions as "4,9–8,9 %", or one value when both ends agree. */
export function formatPercentRange(range: { min: number; max: number }) {
  if (range.min === range.max) return formatABV(range.min);

  return `${one.format(range.min * 100)}–${formatABV(range.max)}`;
}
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

const stages: Record<string, string> = {
  preparation: "Preparação",
  milling: "Moagem",
  mash: "Mostura",
  lautering: "Lavagem",
  boil: "Fervura",
  chilling: "Resfriamento",
  pitching: "Inoculação",
  fermentation: "Fermentação",
  maturation: "Maturação",
  conditioning: "Condicionamento",
};

export const stageLabel = (stage: string) => stages[stage] ?? stage;

/** Seconds as "32 min" or "2 h 10". */
export function formatElapsed(seconds: number) {
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes} min`;
  const rest = minutes % 60;
  return `${Math.floor(minutes / 60)} h${rest ? ` ${String(rest).padStart(2, "0")}` : ""}`;
}

/** The short status of a batch: the day Dn while fermenting. */
export function pillLabel(b: Batch) {
  switch (b.status) {
    case "brew_day":
      return "Brassagem";
    case "fermenting":
      return b.day === undefined ? "Fermentando" : `D${b.day}`;
    case "conditioning":
      return "Condicionando";
    case "planned":
      return "Planejado";
    case "completed":
      return "Concluído";
  }
}

/** The sub-line of an active batch card, from its report. */
export function activeDetail(b: Batch, report?: BatchReport) {
  switch (b.status) {
    case "brew_day": {
      const step = report?.brew?.steps.find((s) => s.status === "current");
      if (!step) return undefined;
      const elapsed = report?.brew?.elapsed_seconds;
      return elapsed ? `${stageLabel(step.stage)} · ${formatElapsed(elapsed)}` : stageLabel(step.stage);
    }
    case "fermenting": {
      const f = report?.fermentation;
      if (!f || f.gravity == null) return undefined;
      const sg = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 3, maximumFractionDigits: 3 }).format(f.gravity);
      return f.temperature_c == null ? sg : `${sg} · ${Math.round(f.temperature_c)} °C`;
    }
    case "conditioning":
      return b.packaged_on ? `Envasado em ${formatDay(b.packaged_on)}` : undefined;
    default:
      return undefined;
  }
}

const clock = new Intl.DateTimeFormat("pt-BR", { hour: "2-digit", minute: "2-digit" });

/** An RFC 3339 time as "08:30" in the local time zone. */
export const formatClock = (iso: string) => clock.format(new Date(iso));

/** Seconds as "32:00". */
export function formatTimer(seconds: number) {
  const s = Math.max(0, Math.floor(seconds));
  return `${String(Math.floor(s / 60)).padStart(2, "0")}:${String(s % 60).padStart(2, "0")}`;
}

/** The brew-day steps in order. */
export const brewStages = [
  "preparation",
  "milling",
  "mash",
  "lautering",
  "boil",
  "chilling",
  "pitching",
] as const;

const points: Record<string, string> = {
  pre_boil: "Pré-fervura",
  post_boil: "Pós-fervura",
  original: "OG",
  fermenter: "No fermentador",
  final: "FG",
};

export const pointLabel = (point: string) => points[point] ?? point;

/** Every stage a measurement or an incident can belong to. */
export const logStages = [...brewStages, "fermentation", "maturation", "conditioning"] as const;

const stamp = new Intl.DateTimeFormat("pt-BR", { day: "numeric", month: "short" });

/** An RFC 3339 time as "3 dez · 08:10" in the local time zone. */
export const formatStamp = (iso: string) => `${stamp.format(new Date(iso)).replace(" de ", " ").replace(".", "")} · ${formatClock(iso)}`;

/** Seconds as "3h05", or "32 min" under one hour. */
export function formatBrewTime(seconds: number) {
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes} min`;

  return `${Math.floor(minutes / 60)}h${String(minutes % 60).padStart(2, "0")}`;
}
