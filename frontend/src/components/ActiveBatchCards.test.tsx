import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it } from "vitest";
import type { Batch, BatchReport, Recipe } from "../api/types";
import { ActiveBatchCards } from "./ActiveBatchCards";

const recipe = (id: number, name: string): Recipe => ({ id, origin_id: id, version: 1, name }) as Recipe;
const batch = (id: number, status: Batch["status"], day?: number): Batch => ({
  id, recipe_id: id, number: 1, status, day,
});

describe("ActiveBatchCards", () => {
  it("shows the pill and the detail of each batch", () => {
    render(
      <MemoryRouter><ActiveBatchCards
        active={[
          { recipe: recipe(1, "Seca de Domingo"), batch: batch(1, "brew_day") },
          { recipe: recipe(2, "Pale do Quintal"), batch: batch(2, "fermenting", 5) },
        ]}
        reports={new Map<number, BatchReport>([
          [1, { brew: { steps: [{ stage: "boil", status: "current" }], elapsed_seconds: 1920 }, tasting: { overall: null } } as BatchReport],
          [2, { fermentation: { gravity: 1.014, temperature_c: 19 }, tasting: { overall: null } } as unknown as BatchReport],
        ])}
      /></MemoryRouter>,
    );

    expect(screen.getByText("Brassagem")).toBeInTheDocument();
    expect(screen.getByText("Fervura · 32 min")).toBeInTheDocument();
    expect(screen.getByText("D5")).toBeInTheDocument();
    expect(screen.getByText("1,014 · 19 °C")).toBeInTheDocument();
  });

  it("renders nothing without active batches", () => {
    const { container } = render(<ActiveBatchCards active={[]} reports={new Map()} />);
    expect(container).toBeEmptyDOMElement();
  });
});
