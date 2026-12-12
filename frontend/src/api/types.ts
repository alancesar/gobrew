// Shapes of the JSON served by internal/presenter, only what the app reads.

export type BatchStatus =
  | "planned"
  | "brew_day"
  | "fermenting"
  | "conditioning"
  | "completed";

export type Verdict = "below" | "within" | "above" | "unknown";

export interface Color {
  srm: number;
  ebc: number;
  hex: string;
}

export interface Range {
  min: number;
  max: number;
}

export interface ColorRange {
  min: Color;
  max: Color;
}

export interface Style {
  id: string;
  slug: string;
  name: string;
  category: string;
  og?: Range;
  fg?: Range;
  bitterness?: Range;
  color?: ColorRange;
  alcohol_by_volume?: Range;
  carbonation?: Range;
}

export interface StyleVerdict {
  og: Verdict;
  fg: Verdict;
  bitterness: Verdict;
  color: Verdict;
  alcohol_by_volume: Verdict;
  in_style: boolean;
}

export interface Contribution {
  points: number;
  gravity_units: number;
  weight_share: number;
  points_share: number;
}

export interface RecipeStats {
  post_boil_gravity: number;
  pre_boil_gravity: number;
  og: number;
  fg: number;
  abv: number;
  abw: number;
  attenuation: number;
  ibu: number;
  ibu_per_hop: number[];
  color: Color;
  bu_gu: number;
  contributions: Contribution[];
  style: StyleVerdict;
}

export type BitternessMethod = "tinseth" | "rager" | "daniels" | "garetz";

export interface Equipment {
  id?: number;
  name: string;
  batch_size_l: number;
  pre_boil_volume_l: number;
  post_boil_volume_l?: number;
  efficiency: number;
  boil_time_min: number;
  bitterness_method: BitternessMethod;
  elevation_m?: number;
}

export interface RecipeFermentable {
  slug?: string;
  name: string;
  maltster?: string;
  country?: string;
  category: string;
  quantity_g: number;
  color_lovibond: number;
  ppg: number;
  late_addition: boolean;
}

export interface RecipeHop {
  slug?: string;
  name: string;
  country?: string;
  quantity_g: number;
  alpha_acids: number;
  form: string;
  application: "boil" | "dry_hopping";
  duration: number;
}

export interface RecipeMisc {
  name: string;
  type: string;
  use: string;
  amount: number;
  unit: string;
  time: number;
  notes?: string;
}

export interface RecipeYeast {
  slug?: string;
  name: string;
  laboratory?: string;
  product?: string;
  quantity_g?: number;
  starter_volume_l?: number;
  form: string;
  attenuation_min: number;
  attenuation_max: number;
  temperature_min_c: number;
  temperature_max_c: number;
  flocculation: string;
}

export interface Recipe {
  id: number;
  origin_id: number;
  version: number;
  name: string;
  style?: Style;
  equipment: Equipment;
  fermentables: RecipeFermentable[];
  hops: RecipeHop[];
  misc: RecipeMisc[];
  yeast: RecipeYeast;
  notes: string;
  stats?: RecipeStats;
}

export interface Check {
  item: string;
  done: boolean;
  not_needed: boolean;
}

export interface Checklist {
  items: Check[];
  done: number;
  total: number;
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
  notes?: string;
  ingredients_bought?: boolean;
  starter_ready?: boolean;
  estimated_cost_cents?: number;
  wort_correction?: number;
  checklist?: Checklist;
}

export interface StepState {
  stage: string;
  status: "pending" | "current" | "done";
}

export interface PlannedActual {
  planned: number;
  actual: number | null;
}

export interface BatchReport {
  brew?: {
    steps: StepState[];
    elapsed_seconds: number;
    og?: PlannedActual;
    fermenter_volume_l?: PlannedActual;
  };
  fermentation?: { gravity: number | null; temperature_c: number | null };
  tasting: { tasted_on?: string; overall: number | null };
}

export interface CatalogFermentable {
  slug: string;
  name: string;
  category: string;
  type: string;
  country?: string;
  color_lovibond: number;
  ppg: number;
}

export interface CatalogHop {
  slug: string;
  name: string;
  country?: string;
  alpha_acids?: Range;
}

export interface CatalogYeast {
  slug: string;
  name: string;
  laboratory: string;
  product?: string;
  form?: string;
  temperature_c?: Range;
  attenuation?: Range;
  flocculation?: string;
}

export interface IbuResult {
  ibu: number;
  per_hop: number[];
  bu_gu: number;
}
