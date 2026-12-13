import { describe, expect, it } from "vitest";
import { colorRequest, emptyGrist, emptyHop, ibuRequest, num } from "./calculators";

describe("calculators", () => {
  it("reads pt-BR decimals and rejects empty text", () => {
    expect(num("1,048")).toBe(1.048);
    expect(num("")).toBeUndefined();
    expect(num("abc")).toBeUndefined();
  });

  it("sends the grist in grams and liters when imperial", () => {
    const row = { ...emptyGrist(), quantity: "10", lovibond: "2", ppg: "37" };
    const req = colorRequest("5", [row], "imperial");

    expect(req?.batch_size_l).toBeCloseTo(18.927, 2);
    expect(req?.fermentables[0].quantity_g).toBeCloseTo(283.5, 1);
  });

  it("waits for a complete row", () => {
    expect(colorRequest("20", [emptyGrist()], "metric")).toBeUndefined();
  });

  it("sends alpha acids as a fraction", () => {
    const hop = { ...emptyHop(), quantity: "30", alpha: "12,5" };
    const req = ibuRequest("tinseth", "1,050", "25", "20", "", [hop], "metric");

    expect(req?.hops[0].alpha_acids).toBe(0.125);
    expect(req?.elevation_m).toBe(0);
  });
});
