import { useQueries, useQuery } from "@tanstack/react-query";
import { api } from "../api/client";
import type { Batch, BatchStatus, CatalogKind } from "../api/types";
import { activeStatuses } from "./format";
import { buildRows, filterByStatus } from "./recipes";

export function useRecipeList(search: string, style: string, status: BatchStatus | "") {
  // Every recipe, for the counters and the sidebar; the filtered list reuses
  // its query when no filter is set.
  const base = useQuery({ queryKey: ["recipes", "", ""], queryFn: () => api.recipes("", "") });
  const filtered = useQuery({
    queryKey: ["recipes", search, style],
    queryFn: () => api.recipes(search, style),
  });
  const batches = useQuery({ queryKey: ["batches"], queryFn: api.batches });

  // Only a recipe past version 1 has batches under other ids.
  const versioned = (base.data ?? []).filter((r) => r.version > 1);
  const versions = useQueries({
    queries: versioned.map((r) => ({
      queryKey: ["versions", r.id],
      queryFn: () => api.recipeVersions(r.id),
    })),
  });

  const versionIDs = new Map<number, number[]>();
  versioned.forEach((r, i) => {
    const list = versions[i]?.data;
    if (list) versionIDs.set(r.origin_id, list.map((v) => v.id));
  });

  const allBatches = batches.data ?? [];
  const everyRow = buildRows(base.data ?? [], allBatches, versionIDs);
  const rows = filterByStatus(buildRows(filtered.data ?? [], allBatches, versionIDs), status);

  // The score of a completed batch lives in its report.
  const done = rows.flatMap((r) => (r.last?.status === "completed" ? [r.last] : []));
  const reports = useQueries({
    queries: done.map((b) => ({
      queryKey: ["report", b.id],
      queryFn: () => api.batchReport(b.id),
    })),
  });
  const tastings = new Map(
    done.map((b, i) => [b.id, reports[i]?.data?.tasting] as const),
  );

  const active = everyRow.flatMap(({ recipe, last }) =>
    last && activeStatuses.includes(last.status) ? [{ recipe, batch: last }] : [],
  );

  return {
    rows,
    everyRow,
    active,
    batches: allBatches,
    tastings,
    loading: filtered.isPending || batches.isPending,
    error: filtered.error ?? batches.error,
  };
}

export function useStyles() {
  return useQuery({ queryKey: ["styles"], queryFn: api.styles });
}

/** The reports of the batches in progress, by batch id. */
export function useActiveReports(active: { batch: Batch }[]) {
  const reports = useQueries({
    queries: active.map(({ batch }) => ({
      queryKey: ["report", batch.id],
      queryFn: () => api.batchReport(batch.id),
    })),
  });

  return new Map(active.map(({ batch }, i) => [batch.id, reports[i]?.data] as const));
}

export function useRecipe(id: number) {
  return useQuery({ queryKey: ["recipe", id], queryFn: () => api.recipe(id) });
}

export function useRecipeVersions(id: number) {
  return useQuery({ queryKey: ["versions", id], queryFn: () => api.recipeVersions(id) });
}

/** The batches of one version of a recipe. */
export function useRecipeBatches(id: number) {
  return useQuery({ queryKey: ["recipe-batches", id], queryFn: () => api.recipeBatches(id) });
}

export function useEquipment() {
  return useQuery({ queryKey: ["equipment"], queryFn: api.equipment });
}

export function useBatches() {
  return useQuery({ queryKey: ["batches"], queryFn: api.batches });
}

export function useCatalogSearch<T>(
  kind: "hops" | "fermentables" | "yeasts",
  search: string,
) {
  return useQuery({
    queryKey: ["catalog", kind, search],
    queryFn: () => api[kind](search) as Promise<T[]>,
    enabled: search.trim().length > 1,
  });
}

export function useBatchReport(id: number) {
  return useQuery({ queryKey: ["report", id], queryFn: () => api.batchReport(id) });
}

export function useBatchLog(id: number) {
  return useQuery({ queryKey: ["log", id], queryFn: () => api.batchLog(id) });
}

export function useGlassware() {
  return useQuery({ queryKey: ["glassware"], queryFn: api.glassware });
}

/** A catalog list, with the search the API takes. */
export function useCatalogList<T>(kind: CatalogKind, search: string) {
  return useQuery({
    queryKey: ["catalog-list", kind, search],
    queryFn: () => api.catalogList<T>(kind, { search: search.trim() }),
  });
}

/** One catalog entry by slug, read when the sheet of an entry opens. */
export function useCatalogItem<T>(kind: CatalogKind, slug: string | undefined) {
  return useQuery({
    queryKey: ["catalog-item", kind, slug],
    queryFn: () => api.catalogItem<T>(kind, slug ?? ""),
    enabled: !!slug,
  });
}
