// Shapes of the JSON served by internal/presenter, only what the app reads.

export type BatchStatus =
  | "planned"
  | "brew_day"
  | "fermenting"
  | "conditioning"
  | "completed";

export interface Color {
  srm: number;
  ebc: number;
  hex: string;
}

export interface Style {
  id: string;
  slug: string;
  name: string;
  category: string;
}

export interface RecipeStats {
  og: number;
  fg: number;
  abv: number;
  ibu: number;
  color: Color;
}

export interface Recipe {
  id: number;
  origin_id: number;
  version: number;
  name: string;
  style?: Style;
  stats?: RecipeStats;
}

export interface Batch {
  id: number;
  recipe_id: number;
  number: number;
  status: BatchStatus;
  day?: number;
  planned_on?: string;
  brewed_on?: string;
  packaged_on?: string;
  completed_on?: string;
}

export interface StepState {
  stage: string;
  status: "pending" | "current" | "done";
}

export interface BatchReport {
  brew?: { steps: StepState[]; elapsed_seconds: number };
  fermentation?: { gravity: number | null; temperature_c: number | null };
  tasting: { tasted_on?: string; overall: number | null };
}
