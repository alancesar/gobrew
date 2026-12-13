import type {
  AlcoholResult,
  Batch,
  BatchLog,
  BatchReport,
  CatalogFermentable,
  CatalogKind,
  CatalogHop,
  CatalogYeast,
  ColorResult,
  EfficiencyResult,
  Equipment,
  EventRecord,
  ForcedCarbonationResult,
  Glassware,
  IbuResult,
  Incident,
  Maturation,
  MaturationAddition,
  Measurement,
  Photo,
  PhotoUpload,
  PrimingResult,
  Recipe,
  RefractometerResult,
  Style,
} from "./types";

export class ApiError extends Error {
  constructor(
    readonly status: number,
    path: string,
    readonly detail?: string,
  ) {
    super(`${path}: ${status}`);
  }
}

async function request<T>(
  method: string,
  path: string,
  body?: unknown,
  params?: Record<string, string>,
): Promise<T> {
  const query = new URLSearchParams(
    Object.entries(params ?? {}).filter(([, v]) => v !== ""),
  ).toString();
  const res = await fetch(query ? `${path}?${query}` : path, {
    method,
    headers: body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });

  if (!res.ok) {
    throw new ApiError(res.status, path, await res.text().catch(() => undefined));
  }

  return res.status === 204 ? (undefined as T) : (res.json() as Promise<T>);
}

const get = <T>(path: string, params?: Record<string, string>) =>
  request<T>("GET", path, undefined, params);

/** The body of a recipe: what the API takes on POST and PUT. */
export interface RecipeBody {
  name: string;
  style_slug: string;
  equipment: Equipment;
  fermentables: Recipe["fermentables"];
  hops: Recipe["hops"];
  misc: Recipe["misc"];
  yeast: Recipe["yeast"];
  notes: string;
}

export interface BatchBody {
  recipe_id: number;
  planned_on?: string;
  brewed_on?: string;
  packaged_on?: string;
  completed_on?: string;
  notes?: string;
  ingredients_bought?: boolean;
  starter_ready?: boolean;
  estimated_cost_cents?: number;
  wort_correction?: number;
}

export interface StepBody {
  started_at?: string;
  completed_at?: string;
}

/** A logbook entry; a value left out is not measured. */
export interface MeasurementBody {
  stage: string;
  taken_at: string;
  point?: string;
  description: string;
  volume_l?: number;
  temperature_c?: number;
  ph?: number;
  gravity?: number;
  gravity_unit?: "sg" | "brix";
}

/** A fermentation event; days are Dn, times RFC 3339, a value left out is not set. */
export interface EventBody {
  kind: string;
  start_day: number;
  end_day: number;
  started_at?: string;
  ended_at?: string;
  description: string;
  temperature_c?: number;
  hop?: number;
  quantity_g?: number;
}

/** The maturation step; dates are YYYY-MM-DD. */
export interface MaturationBody {
  vessel?: string;
  barrel?: string;
  started_on?: string;
  days?: number;
  temperature_c?: number;
  ended_on?: string;
  notes?: string;
}

export interface MaturationAdditionBody {
  misc?: number;
  name?: string;
  amount?: number;
  unit?: string;
  added_at: string;
  removed_at?: string;
  notes?: string;
}

/** Forced carbonation gives pressure, temperature and elevation; priming gives target volumes and sugar. */
export interface CarbonationBody {
  method: "forced" | "priming";
  pressure_bar?: number;
  temperature_c?: number;
  elevation_m?: number;
  target_volumes?: number;
  sugar?: string;
  volume_l?: number;
  days: number;
}

/** Volumes in liters; `losses_l` left out is derived, 0 is a value. */
export interface PackagingBody {
  keg_volume_l?: number;
  bottle_count: number;
  bottle_size_l?: number;
  losses_l?: number;
  label?: string;
}

export interface ConditioningBody {
  days: number;
  temperature_c?: number;
  ended_on?: string;
  notes?: string;
}

/** Scores in [0, 5]; a score left out is not given. */
export interface TastingBody {
  tasted_on?: string;
  appearance?: number;
  aroma?: number;
  flavor?: number;
  body?: number;
  carbonation?: number;
  overall?: number;
  impressions?: string;
  next_time?: string;
}

export interface IncidentBody {
  stage: string;
  occurred_at: string;
  title: string;
  description: string;
  severity: string;
}

export interface AlcoholRequest {
  og: number;
  fg: number;
  gravity_unit: "sg" | "brix";
}

export interface RefractometerRequest {
  og_brix: number;
  fg_brix?: number;
  wort_correction?: number;
}

export interface ForcedCarbonationRequest {
  pressure_bar: number;
  temperature_c: number;
  elevation_m: number;
}

export interface PrimingRequest {
  target_volumes: number;
  temperature_c: number;
  volume_l: number;
  sugar: "sucrose" | "dextrose";
}

export interface GristItem {
  category: string;
  quantity_g: number;
  color_lovibond: number;
  ppg: number;
  late_addition?: boolean;
}

export interface ColorRequest {
  batch_size_l: number;
  fermentables: GristItem[];
}

export interface EfficiencyRequest {
  measured_gravity: number;
  volume_l: number;
  pre_boil: boolean;
  fermentables: GristItem[];
}

export interface IbuRequest {
  method: string;
  wort_gravity: number;
  wort_volume_l: number;
  batch_size_l: number;
  elevation_m: number;
  hops: {
    quantity_g: number;
    alpha_acids: number;
    form: string;
    application: string;
    duration: number;
  }[];
}

/** Sends a file to the object storage with the presigned request, as is. */
export async function uploadToStorage(upload: PhotoUpload, file: Blob) {
  const res = await fetch(upload.url, {
    method: upload.method,
    headers: upload.headers ?? undefined,
    body: file,
  });

  if (!res.ok) throw new ApiError(res.status, "photo upload");
}

export const api = {
  recipes: (search: string, style: string) =>
    get<Recipe[]>("/api/recipes", { search, style }),
  recipe: (id: number) => get<Recipe>(`/api/recipes/${id}`),
  recipeVersions: (id: number) => get<Recipe[]>(`/api/recipes/${id}/versions`),
  recipeBatches: (id: number) => get<Batch[]>(`/api/recipes/${id}/batches`),
  createRecipe: (body: RecipeBody) => request<Recipe>("POST", "/api/recipes", body),
  updateRecipe: (id: number, body: RecipeBody) =>
    request<Recipe>("PUT", `/api/recipes/${id}`, body),
  deleteRecipe: (id: number) => request<void>("DELETE", `/api/recipes/${id}`),

  equipment: () => get<Equipment[]>("/api/equipment"),
  createEquipment: (body: Equipment) => request<Equipment>("POST", "/api/equipment", body),
  updateEquipment: (id: number, body: Equipment) =>
    request<Equipment>("PUT", `/api/equipment/${id}`, body),
  deleteEquipment: (id: number) => request<void>("DELETE", `/api/equipment/${id}`),

  batches: () => get<Batch[]>("/api/batches"),
  batch: (id: number) => get<Batch>(`/api/batches/${id}`),
  createBatch: (body: BatchBody) => request<Batch>("POST", "/api/batches", body),
  updateBatch: (id: number, body: BatchBody) =>
    request<Batch>("PUT", `/api/batches/${id}`, body),
  batchReport: (id: number) => get<BatchReport>(`/api/batches/${id}/report`),
  batchLog: (id: number) => get<BatchLog>(`/api/batches/${id}/log`),

  saveStep: (id: number, stage: string, body: StepBody) =>
    request<void>("PUT", `/api/batches/${id}/steps/${stage}`, body),
  deleteStep: (id: number, stage: string) =>
    request<void>("DELETE", `/api/batches/${id}/steps/${stage}`),
  saveAddition: (id: number, kind: "hop" | "misc", index: number, addedAt: string) =>
    request<void>("PUT", `/api/batches/${id}/${kind}-additions/${index}`, { added_at: addedAt }),
  deleteAddition: (id: number, kind: "hop" | "misc", index: number) =>
    request<void>("DELETE", `/api/batches/${id}/${kind}-additions/${index}`),

  addMeasurement: (id: number, body: MeasurementBody) =>
    request<Measurement>("POST", `/api/batches/${id}/measurements`, body),
  updateMeasurement: (id: number, measurementID: number, body: MeasurementBody) =>
    request<Measurement>("PUT", `/api/batches/${id}/measurements/${measurementID}`, body),
  deleteMeasurement: (id: number, measurementID: number) =>
    request<void>("DELETE", `/api/batches/${id}/measurements/${measurementID}`),

  addEvent: (id: number, body: EventBody) =>
    request<EventRecord>("POST", `/api/batches/${id}/events`, body),
  updateEvent: (id: number, eventID: number, body: EventBody) =>
    request<EventRecord>("PUT", `/api/batches/${id}/events/${eventID}`, body),
  deleteEvent: (id: number, eventID: number) =>
    request<void>("DELETE", `/api/batches/${id}/events/${eventID}`),

  saveMaturation: (id: number, body: MaturationBody) =>
    request<Maturation>("PUT", `/api/batches/${id}/maturation`, body),
  deleteMaturation: (id: number) => request<void>("DELETE", `/api/batches/${id}/maturation`),
  addMaturationAddition: (id: number, body: MaturationAdditionBody) =>
    request<MaturationAddition>("POST", `/api/batches/${id}/maturation/additions`, body),
  updateMaturationAddition: (id: number, additionID: number, body: MaturationAdditionBody) =>
    request<MaturationAddition>("PUT", `/api/batches/${id}/maturation/additions/${additionID}`, body),
  deleteMaturationAddition: (id: number, additionID: number) =>
    request<void>("DELETE", `/api/batches/${id}/maturation/additions/${additionID}`),

  saveCarbonation: (id: number, body: CarbonationBody) =>
    request<void>("PUT", `/api/batches/${id}/carbonation`, body),
  deleteCarbonation: (id: number) => request<void>("DELETE", `/api/batches/${id}/carbonation`),
  savePackaging: (id: number, body: PackagingBody) =>
    request<void>("PUT", `/api/batches/${id}/packaging`, body),
  deletePackaging: (id: number) => request<void>("DELETE", `/api/batches/${id}/packaging`),
  saveConditioning: (id: number, body: ConditioningBody) =>
    request<void>("PUT", `/api/batches/${id}/conditioning`, body),
  deleteConditioning: (id: number) => request<void>("DELETE", `/api/batches/${id}/conditioning`),
  saveTasting: (id: number, body: TastingBody) =>
    request<void>("PUT", `/api/batches/${id}/tasting`, body),
  deleteTasting: (id: number) => request<void>("DELETE", `/api/batches/${id}/tasting`),

  addIncident: (id: number, body: IncidentBody) =>
    request<Incident>("POST", `/api/batches/${id}/incidents`, body),
  requestPhotoUpload: (id: number, incidentID: number, contentType: string) =>
    request<PhotoUpload>("POST", `/api/batches/${id}/incidents/${incidentID}/photos/upload`, {
      content_type: contentType,
    }),
  addPhoto: (id: number, incidentID: number, key: string) =>
    request<Photo>("POST", `/api/batches/${id}/incidents/${incidentID}/photos`, { key }),

  styles: () => get<Style[]>("/api/catalog/styles"),
  hops: (search: string) => get<CatalogHop[]>("/api/catalog/hops", { search }),
  fermentables: (search: string) =>
    get<CatalogFermentable[]>("/api/catalog/fermentables", { search }),
  yeasts: (search: string) => get<CatalogYeast[]>("/api/catalog/yeasts", { search }),
  glassware: () => get<Glassware[]>("/api/catalog/glassware"),
  /** A catalog list with its search; styles also filter by BJCP category. */
  catalogList: <T>(kind: CatalogKind, params: Record<string, string>) =>
    get<T[]>(`/api/catalog/${kind}`, params),
  catalogItem: <T>(kind: CatalogKind, slug: string) =>
    get<T>(`/api/catalog/${kind}/${encodeURIComponent(slug)}`),

  ibu: (body: IbuRequest) => request<IbuResult>("POST", "/api/calculators/ibu", body),
  alcohol: (body: AlcoholRequest) =>
    request<AlcoholResult>("POST", "/api/calculators/alcohol", body),
  refractometer: (body: RefractometerRequest) =>
    request<RefractometerResult>("POST", "/api/calculators/refractometer", body),
  forcedCarbonation: (body: ForcedCarbonationRequest) =>
    request<ForcedCarbonationResult>("POST", "/api/calculators/carbonation/forced", body),
  priming: (body: PrimingRequest) =>
    request<PrimingResult>("POST", "/api/calculators/carbonation/priming", body),
  color: (body: ColorRequest) => request<ColorResult>("POST", "/api/calculators/color", body),
  efficiency: (body: EfficiencyRequest) =>
    request<EfficiencyResult>("POST", "/api/calculators/efficiency", body),
};
