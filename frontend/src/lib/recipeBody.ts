import type { RecipeBody } from "../api/client";
import type { Recipe } from "../api/types";

/** The body that stores r, as is, with the same style and equipment. */
export function toBody(r: Recipe): RecipeBody {
  return {
    name: r.name,
    style_slug: r.style?.slug ?? "",
    equipment: r.equipment,
    fermentables: r.fermentables,
    hops: r.hops,
    misc: r.misc,
    yeast: r.yeast,
    notes: r.notes,
  };
}

/** The body of a copy of r under a new name. */
export function duplicateBody(r: Recipe): RecipeBody {
  return { ...toBody(r), name: `${r.name} (cópia)` };
}

/** A recipe body with only a name, for a new recipe. */
export function emptyBody(name: string, styleSlug: string, equipment: Recipe["equipment"]): RecipeBody {
  return {
    name,
    style_slug: styleSlug,
    equipment,
    fermentables: [],
    hops: [],
    misc: [],
    yeast: {
      name: "",
      form: "dry",
      attenuation_min: 0.7,
      attenuation_max: 0.8,
      temperature_min_c: 15,
      temperature_max_c: 22,
      flocculation: "medium",
    },
    notes: "",
  };
}
