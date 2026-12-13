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
  glassware?: Glassware;
  tags?: string[];
  country?: string;
  commercial_examples?: string[];
  overall_impression?: string;
  aroma?: string;
  appearance?: string;
  flavor?: string;
  mouthfeel?: string;
  comments?: string;
  history?: string;
  characteristic_ingredients?: string;
}

export interface Glassware {
  slug: string;
  name: string;
  default: boolean;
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

export type Stage =
  | "preparation"
  | "milling"
  | "mash"
  | "lautering"
  | "boil"
  | "chilling"
  | "pitching"
  | "fermentation"
  | "maturation"
  | "conditioning";

export type Point = "pre_boil" | "post_boil" | "original" | "fermenter" | "final";

export interface StepState {
  stage: string;
  status: "pending" | "current" | "done";
  started_at?: string;
  completed_at?: string;
}

export interface PlannedActual {
  planned: number;
  actual: number | null;
}

/** A boil hop or misc ingredient of the recipe, by index in its list. */
export interface BoilAddition {
  ingredient: "hop" | "misc";
  index: number;
  minute: number;
  added_at?: string;
}

export interface BrewReport {
  steps: StepState[];
  steps_done?: number;
  elapsed_seconds: number;
  boil?: BoilAddition[];
  pre_boil_volume_l?: PlannedActual;
  pre_boil_gravity?: PlannedActual;
  post_boil_volume_l?: PlannedActual;
  og?: PlannedActual;
  fermenter_volume_l?: PlannedActual;
  /** Brewhouse efficiency so far, as a fraction; null until measured. */
  efficiency?: number | null;
  pending?: Point[];
  pitch?: EventRecord | null;
}

export type Severity = "low" | "medium" | "high";

export interface Photo {
  id: number;
  key: string;
  content_type: string;
  uploaded_at: string;
}

export interface Incident {
  id: number;
  stage: string;
  occurred_at: string;
  title: string;
  description: string;
  severity: Severity;
  photos: Photo[];
}

export interface IncidentState extends Incident {
  day: number | null;
}

export interface BatchReport {
  brew?: BrewReport;
  fermentation?: FermentationReport;
  maturation?: MaturationReport;
  carbonation?: CarbonationReport;
  packaging?: PackagingReport;
  conditioning?: ConditioningReport;
  result?: ResultReport;
  tasting: TastingReport;
  incidents?: IncidentState[];
}

export interface StepLog {
  stage: string;
  started_at?: string;
  completed_at?: string;
}

export interface Measurement {
  id: number;
  stage: string;
  taken_at: string;
  point?: Point;
  description: string;
  volume_l?: number;
  temperature_c?: number;
  ph?: number;
  gravity?: number;
  gravity_unit?: "sg" | "brix";
}

export interface HopAddition {
  hop: number;
  added_at: string;
}

export interface MiscAddition {
  misc: number;
  added_at: string;
}

export interface BatchLog {
  steps: StepLog[];
  hop_additions: HopAddition[];
  misc_additions: MiscAddition[];
  measurements: Measurement[];
  events: EventRecord[];
  maturation: Maturation | null;
  maturation_additions: MaturationAddition[];
  incidents: Incident[];
  carbonation?: Carbonation | null;
  packaging?: Packaging | null;
  conditioning?: Conditioning | null;
  tasting?: Tasting | null;
}

export interface PresignedRequest {
  method: string;
  url: string;
  headers: Record<string, string> | null;
  expires_at?: string;
}

export interface PhotoUpload extends PresignedRequest {
  key: string;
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

export type CatalogKind = "styles" | "hops" | "fermentables" | "yeasts";

export interface CatalogHop {
  slug: string;
  name: string;
  country?: string;
  alpha_acids?: Range;
  beta_acids?: Range;
  alpha_level?: string;
  alt_names?: string[];
  description?: string;
  purposes?: string[];
  flavors?: { name: string; category: string }[];
  substitutes?: string[];
  pairings?: string[];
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
  alcohol_tolerance?: string;
  alcohol_tolerance_abv?: number;
  alt_names?: string[];
  description?: string;
}

export interface IbuResult {
  ibu: number;
  per_hop: number[];
  bu_gu: number;
}

export interface AlcoholResult {
  abv: number;
  abw: number;
  attenuation: number;
}

export interface RefractometerResult {
  og_sg: number;
  fg_sg?: number;
}

export interface ForcedCarbonationResult {
  volumes_co2: number;
}

export interface PrimingResult {
  residual_co2: number;
  sugar: string;
  sugar_g: number;
}

export interface ColorResult {
  color: { srm: number; ebc: number; hex: string };
}

export interface EfficiencyResult {
  efficiency: number;
}

export type EventKind = "pitch" | "krausen" | "dry_hop" | "diacetyl_rest" | "cold_crash";

/** Something planned for, or done to, a batch over a range of days Dn. */
export interface EventRecord {
  id: number;
  kind: EventKind;
  start_day: number;
  end_day: number;
  started_at?: string;
  ended_at?: string;
  description: string;
  temperature_c?: number;
  /** Index of the dry hop in the recipe. */
  hop?: number;
  quantity_g?: number;
  generation?: number;
  hydrated?: boolean;
}

export interface EventState extends EventRecord {
  status: "pending" | "current" | "done";
  started_day: number | null;
  ended_day: number | null;
}

export type Vessel = "primary" | "secondary" | "barrel";

export interface Maturation {
  vessel?: Vessel;
  barrel?: string;
  started_on?: string;
  days?: number;
  temperature_c?: number;
  ended_on?: string;
  notes?: string;
}

export interface MaturationAddition {
  id: number;
  misc?: number;
  name?: string;
  amount?: number;
  unit?: string;
  added_at: string;
  removed_at?: string;
  notes?: string;
}

export interface MaturationAdditionState extends MaturationAddition {
  resolved_name: string;
  resolved_amount: number;
  resolved_unit?: string;
  added_day: number | null;
  removed_day: number | null;
  contact_days: number;
}

/** A gravity measurement with its day Dn and the corrected SG. */
export interface Reading extends Measurement {
  day: number;
  sg: number;
}

export interface PHReading extends Measurement {
  day: number | null;
}

export interface Comparison {
  planned: number;
  actual: number | null;
}

export interface ProjectionPoint {
  day: number;
  gravity: number;
}

export interface FermentationReport {
  readings: Reading[];
  gravity: number | null;
  attenuation: Comparison;
  alcohol: Comparison;
  temperature_c: number | null;
  target_temperature_c: Range;
  target_event?: string;
  in_range: boolean;
  pitched_at?: string;
  projection: { final_gravity: number; points: ProjectionPoint[] } | null;
  done_by?: string;
  events: EventState[];
  stability: { previous: Reading | null; latest: Reading | null; stable: boolean };
  final_gravity: Comparison;
}

export interface MaturationReport {
  active: boolean;
  status: "pending" | "current" | "done";
  maturation: Maturation | null;
  started_on?: string;
  started_day: number | null;
  days: number;
  ready_on?: string;
  ready_day: number | null;
  ended_on?: string;
  ended_day: number | null;
  elapsed_days: number | null;
  remaining_days: number | null;
  progress: number | null;
  additions: MaturationAdditionState[];
  readings: Reading[];
  gravity: number | null;
  ph_readings: PHReading[];
  ph: number | null;
  temperature_c: number | null;
  target_temperature_c: number | null;
  in_range: boolean;
}

export type CarbonationMethod = "forced" | "priming";

export type Sugar = "sucrose" | "dextrose";

/** How a batch was carbonated; what does not apply is null. */
export interface Carbonation {
  method: CarbonationMethod;
  pressure_bar: number | null;
  temperature_c: number | null;
  elevation_m: number | null;
  target_volumes: number | null;
  sugar?: Sugar;
  volume_l: number | null;
  days: number;
}

export interface Packaging {
  keg_volume_l: number | null;
  bottle_count: number;
  bottle_size_l: number | null;
  losses_l: number | null;
  label?: string;
}

export interface Conditioning {
  days: number;
  temperature_c: number | null;
  ended_on?: string;
  notes?: string;
}

/** The scores are in [0, 5], null while not given. */
export interface Tasting {
  tasted_on?: string;
  appearance: number | null;
  aroma: number | null;
  flavor: number | null;
  body: number | null;
  carbonation: number | null;
  overall: number | null;
  impressions?: string;
  next_time?: string;
}

export interface CarbonationReport {
  style_target: Range | null;
  carbonation: Carbonation | null;
  volumes: number | null;
  verdict: Verdict;
  elevation_m: number | null;
  temperature_c: number | null;
  volume_l: number | null;
  residual_co2: number | null;
  priming_sugar_g: number | null;
}

export interface PackagingReport {
  packaged_on?: string;
  day: number | null;
  packaging: Packaging | null;
  bottle_volume_l: number | null;
  total_volume_l: number | null;
  losses_l: number | null;
}

export interface ConditioningReport {
  status: "pending" | "current" | "done";
  started_on?: string;
  started_day: number | null;
  conditioning: Conditioning | null;
  days: number;
  temperature_c: number | null;
  ready_on?: string;
  ready_day: number | null;
  ended_on?: string;
  ended_day: number | null;
  elapsed_days: number | null;
  remaining_days: number | null;
  progress: number | null;
}

/** Planned and actual values of the finished beer; strengths are fractions. */
export interface ResultReport {
  og: Comparison;
  fg: Comparison;
  abv: Comparison;
  abw: Comparison;
  attenuation: Comparison;
}

export interface TastingReport {
  tasted_on?: string;
  day: number | null;
  days_after_packaging: number | null;
  tasting: Tasting | null;
  overall: number | null;
}
