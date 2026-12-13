import { describe, expect, it } from "vitest";
import {
  buguLabel,
  buguPosition,
  formatMass,
  formatTemperature,
  formatVolume,
  fromApiElevation,
  fromApiPressure,
  parseDecimal,
  rulerPosition,
  sgFromBrix,
  toApiElevation,
  toApiPressure,
} from "./measure";

describe("units", () => {
  it("formats masses in the display system", () => {
    expect(formatMass(4500, "metric")).toBe("4,50 kg");
    expect(formatMass(20, "metric")).toBe("20 g");
    expect(formatMass(28.349523125, "imperial")).toBe("1,0 oz");
    expect(formatMass(4535.92, "imperial")).toBe("10,00 lb");
  });

  it("formats volumes and temperatures", () => {
    expect(formatVolume(23, "metric")).toBe("23,0 L");
    expect(formatVolume(3.785411784, "imperial")).toBe("1,00 gal");
    expect(formatTemperature(20, "metric")).toBe("20 °C");
    expect(formatTemperature(20, "imperial")).toBe("68 °F");
  });
});

describe("pressure and elevation", () => {
  it("converts bar and meters to psi and feet and back", () => {
    expect(fromApiPressure(1, "metric")).toBe(1);
    expect(fromApiPressure(1, "imperial")).toBeCloseTo(14.5038, 3);
    expect(toApiPressure(fromApiPressure(0.83, "imperial"), "imperial")).toBeCloseTo(0.83);
    expect(fromApiElevation(760, "imperial")).toBeCloseTo(2493.4, 1);
    expect(toApiElevation(fromApiElevation(760, "imperial"), "imperial")).toBeCloseTo(760);
    expect(toApiElevation(760, "metric")).toBe(760);
  });
});

describe("parseDecimal", () => {
  it("reads pt-BR numbers", () => {
    expect(parseDecimal("186,40")).toBe(186.4);
    expect(parseDecimal("1.234,5")).toBe(1234.5);
    expect(parseDecimal("")).toBeNaN();
  });
});

describe("rulerPosition", () => {
  const range = { min: 1.045, max: 1.06 };

  it("puts the style range in the middle third", () => {
    expect(rulerPosition(1.045, range)).toBeCloseTo(1 / 3);
    expect(rulerPosition(1.06, range)).toBeCloseTo(2 / 3);
  });

  it("clamps values off the ruler", () => {
    expect(rulerPosition(0.9, range)).toBe(0);
    expect(rulerPosition(1.2, range)).toBe(1);
  });
});

describe("BU:GU", () => {
  it("labels the malty ↔ hoppy scale", () => {
    expect(buguLabel(0.4)).toBe("maltada");
    expect(buguLabel(0.7)).toBe("equilibrada");
    expect(buguLabel(1.0)).toBe("lupulada");
    expect(buguPosition(0.3)).toBe(0);
    expect(buguPosition(1.2)).toBeCloseTo(1);
  });
});

describe("sgFromBrix", () => {
  it("divides by the WCF before converting to SG", () => {
    expect(sgFromBrix(10.7, 1.04)).toBeCloseTo(1.041, 3);
    expect(sgFromBrix(10.7)).toBeCloseTo(1.041, 3);
    expect(sgFromBrix(12, 1)).toBeCloseTo(1.048, 3);
  });
});
