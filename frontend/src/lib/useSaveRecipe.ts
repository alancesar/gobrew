import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router-dom";
import { api } from "../api/client";
import type { Recipe } from "../api/types";
import { toBody } from "./recipeBody";

/**
 * Saves a changed recipe. A recipe with batches is stored as its next version,
 * so the app moves to the id the API answers with.
 */
export function useSaveRecipe(current: Recipe) {
  const client = useQueryClient();
  const navigate = useNavigate();

  return useMutation({
    mutationFn: (next: Recipe) => api.updateRecipe(current.id, toBody(next)),
    onSuccess: async (saved) => {
      await client.invalidateQueries();
      if (saved.id !== current.id) navigate(`/recipes/${saved.id}`);
    },
  });
}

/** The recipe with the item at index i of a list replaced, or removed for null. */
export function replaceAt<T>(list: T[], i: number, item: T | null) {
  return item === null ? list.filter((_, j) => j !== i) : list.map((x, j) => (j === i ? item : x));
}
