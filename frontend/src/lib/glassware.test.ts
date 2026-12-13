import { describe, expect, it } from "vitest";
import type { Glassware, Style } from "../api/types";
import { glassNumber, groupColor, groupGlassware, srmColor } from "./glassware";

const glassware: Glassware[] = [
  { slug: "tumbler", name: "Tumbler", default: false },
  { slug: "shaker", name: "Shaker", default: true },
  { slug: "seidel", name: "Seidel", default: false },
];

const style = (id: string, glass?: string, srm?: number): Style => ({
  id,
  slug: id.toLowerCase(),
  name: `Style ${id}`,
  category: id.slice(0, 2),
  glassware: glass ? glassware.find((g) => g.slug === glass) : undefined,
  color: srm === undefined ? undefined : {
    min: { srm, ebc: srm * 1.97, hex: "#000000" },
    max: { srm, ebc: srm * 1.97, hex: "#000000" },
  },
});

describe("groupGlassware", () => {
  const groups = groupGlassware(glassware, [
    style("24A", "tumbler"),
    style("02A", "shaker"),
    style("27A"),
    style("01A", "tumbler"),
  ]);

  it("lists the styles of each glass by BJCP code", () => {
    expect(groups.withStyles.map((g) => g.glass.slug)).toEqual(["tumbler"]);
    expect(groups.withStyles[0].styles.map((s) => s.id)).toEqual(["01A", "24A"]);
  });

  it("keeps glasses without a style apart", () => {
    expect(groups.spare.map((g) => g.glass.slug)).toEqual(["seidel"]);
  });

  it("serves the styles with no glass, and the default one, in the default glass", () => {
    expect(groups.fallback?.glass.slug).toBe("shaker");
    expect(groups.fallback?.styles.map((s) => s.id)).toEqual(["02A", "27A"]);
  });
});

describe("srmColor", () => {
  it("returns the stop colors and clamps outside 1 to 40", () => {
    expect(srmColor(3)).toBe("#ffca5a");
    expect(srmColor(0)).toBe(srmColor(1));
    expect(srmColor(100)).toBe(srmColor(40));
  });

  it("blends between two stops", () => {
    expect(srmColor(4.5)).toMatch(/^#[0-9a-f]{6}$/);
  });
});

describe("groupColor", () => {
  it("falls back to amber when no style has a color", () => {
    expect(groupColor([style("01A")])).toBe(srmColor(7));
  });

  it("uses the mean color of the styles", () => {
    expect(groupColor([style("01A", undefined, 3), style("01B", undefined, 9)])).toBe(srmColor(6));
  });
});

describe("glass order", () => {
  it("lists glasses in the catalog's order, whatever the API's", () => {
    const shuffled = [...glassware].reverse();
    const groups = groupGlassware(shuffled, [style("24A", "tumbler"), style("01A", "seidel")]);

    expect(groups.withStyles.map((g) => g.glass.slug)).toEqual(["tumbler", "seidel"]);
    expect(glassNumber("tumbler")).toBe(1);
    expect(glassNumber("taster")).toBe(17);
  });
});
