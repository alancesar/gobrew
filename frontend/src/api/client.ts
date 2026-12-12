import type {
  Batch,
  BatchReport,
  CatalogFermentable,
  CatalogHop,
  CatalogYeast,
  Equipment,
  IbuResult,
  Recipe,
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

  styles: () => get<Style[]>("/api/catalog/styles"),
  hops: (search: string) => get<CatalogHop[]>("/api/catalog/hops", { search }),
  fermentables: (search: string) =>
    get<CatalogFermentable[]>("/api/catalog/fermentables", { search }),
  yeasts: (search: string) => get<CatalogYeast[]>("/api/catalog/yeasts", { search }),

  ibu: (body: IbuRequest) => request<IbuResult>("POST", "/api/calculators/ibu", body),
};
