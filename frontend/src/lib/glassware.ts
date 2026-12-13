import type { Glassware, Style } from "../api/types";

/** One glass with the styles that name it. */
export interface GlassGroup {
  glass: Glassware;
  styles: Style[];
}

export interface GlassGroups {
  /** Glasses some style recommends, in the catalog's order. */
  withStyles: GlassGroup[];
  /** Glasses no style recommends yet. */
  spare: GlassGroup[];
  /** The default glass and the styles served in it. */
  fallback?: GlassGroup;
}

/** The catalog's order of the glasses, which the API lists alphabetically. */
export const glassOrder = [
  "tumbler", "pint", "chalice", "shaker", "snifter", "mug", "flute", "stange", "pilsner",
  "tulip", "weizen", "ipa-glass", "stemmed", "oversized-wine", "seidel", "beer-boot", "taster",
];

/** The number of a glass in the catalog, from 1; unknown glasses come last. */
export function glassNumber(slug: string) {
  const i = glassOrder.indexOf(slug);

  return i < 0 ? glassOrder.length + 1 : i + 1;
}

/** Pt-BR names for the second line of a glass card. */
export const glassSubtitle: Record<string, string> = {
  tumbler: "Copo de Witbier",
  pint: "Nonic inglês",
  chalice: "Chalice",
  shaker: "Caldereta · pint americano",
  snifter: "Taça de conhaque",
  mug: "Caneca · Stein",
  flute: "Taça flauta",
  stange: "Copo cilíndrico",
  pilsner: "Lager tcheca e alemã",
  tulip: "Tulip",
  weizen: "Copo de trigo",
  "ipa-glass": "IPA glass",
  stemmed: "Taça de haste",
  "oversized-wine": "Taça de vinho grande",
  seidel: "Caneca alemã",
  "beer-boot": "Bota de cerveja",
  taster: "Copo de degustação",
};

/** Pt-BR names shown instead of the catalog's English ones. */
export const glassName: Record<string, string> = {
  chalice: "Cálice",
  snifter: "Snifter",
  flute: "Flûte",
  tulip: "Tulipa",
  "ipa-glass": "Copo IPA",
};

export const glassLabel = (g: Glassware) => glassName[g.slug] ?? g.name;

/** Splits the catalog's styles by the glass they recommend. */
export function groupGlassware(glassware: Glassware[], styles: Style[]): GlassGroups {
  const bySlug = new Map<string, Style[]>();
  const fallbackStyles: Style[] = [];
  const defaultSlug = glassware.find((g) => g.default)?.slug;

  for (const style of styles) {
    const slug = style.glassware?.slug;
    if (!slug || slug === defaultSlug) {
      fallbackStyles.push(style);
      continue;
    }
    bySlug.set(slug, [...(bySlug.get(slug) ?? []), style]);
  }

  const byCode = (a: Style, b: Style) => a.id.localeCompare(b.id, "en");
  const groups = [...glassware]
    .sort((a, b) => glassNumber(a.slug) - glassNumber(b.slug))
    .filter((g) => !g.default)
    .map((glass) => ({ glass, styles: (bySlug.get(glass.slug) ?? []).sort(byCode) }));
  const def = glassware.find((g) => g.default);

  return {
    withStyles: groups.filter((g) => g.styles.length > 0),
    spare: groups.filter((g) => g.styles.length === 0),
    fallback: def ? { glass: def, styles: fallbackStyles.sort(byCode) } : undefined,
  };
}

/** SRM to color: the stops are the shades of the beer swatches in the wireframe. */
const srmStops: [number, string][] = [
  [1, "#FFE699"],
  [3, "#FFCA5A"],
  [6, "#F8A600"],
  [9, "#E58500"],
  [13, "#CF6900"],
  [17, "#BB5100"],
  [21, "#9B3200"],
  [30, "#5A0A02"],
  [40, "#2A0500"],
];

export const srmGradient = `linear-gradient(90deg, ${srmStops
  .map(([srm, hex]) => `${hex} ${(((srm - 1) / 39) * 100).toFixed(1)}%`)
  .join(", ")})`;

const channels = (hex: string) =>
  [1, 3, 5].map((i) => Number.parseInt(hex.slice(i, i + 2), 16));

/** The shade of a beer by its color in SRM, between the stops. */
export function srmColor(srm: number) {
  const value = Math.min(40, Math.max(1, srm));
  const upper = srmStops.findIndex(([stop]) => stop >= value);
  if (upper <= 0) return srmStops[0][1].toLowerCase();

  const [s0, c0] = srmStops[upper - 1];
  const [s1, c1] = srmStops[upper];
  const t = (value - s0) / (s1 - s0);
  const [a, b] = [channels(c0), channels(c1)];

  return `#${a.map((v, i) => Math.round(v + (b[i] - v) * t).toString(16).padStart(2, "0")).join("")}`;
}

/** The middle of a style's color range, in SRM; undefined when it has none. */
export function styleSrm(style: Style) {
  return style.color ? (style.color.min.srm + style.color.max.srm) / 2 : undefined;
}

/** The shade of a glass: the mean color of its styles, or amber without one. */
export function groupColor(styles: Style[]) {
  const values = styles.flatMap((s) => styleSrm(s) ?? []);
  if (values.length === 0) return srmColor(7);

  return srmColor(values.reduce((sum, v) => sum + v, 0) / values.length);
}
