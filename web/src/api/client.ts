import type { Batch, BatchReport, Recipe, Style } from "./types";

async function get<T>(path: string, params?: Record<string, string>): Promise<T> {
  const query = new URLSearchParams(
    Object.entries(params ?? {}).filter(([, v]) => v !== ""),
  ).toString();
  const res = await fetch(query ? `${path}?${query}` : path);

  if (!res.ok) {
    throw new Error(`${path}: ${res.status}`);
  }

  return res.json() as Promise<T>;
}

export const api = {
  recipes: (search: string, style: string) =>
    get<Recipe[]>("/api/recipes", { search, style }),
  recipeVersions: (id: number) => get<Recipe[]>(`/api/recipes/${id}/versions`),
  batches: () => get<Batch[]>("/api/batches"),
  batchReport: (id: number) => get<BatchReport>(`/api/batches/${id}/report`),
  styles: () => get<Style[]>("/api/catalog/styles"),
};
