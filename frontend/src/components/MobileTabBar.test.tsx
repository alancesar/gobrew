import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it } from "vitest";
import { MobileTabBar } from "./MobileTabBar";

describe("MobileTabBar", () => {
  it("links Receitas, Lotes, Nova receita and Catálogo and disables what comes later", () => {
    render(<MemoryRouter><MobileTabBar /></MemoryRouter>);

    expect(screen.getByRole("link", { name: "Receitas" })).toHaveAttribute("href", "/");
    expect(screen.getByRole("link", { name: "Lotes" })).toHaveAttribute("href", "/batches");
    expect(screen.getByRole("link", { name: "Nova receita" })).toHaveAttribute("href", "/recipes/new");
    expect(screen.getByRole("link", { name: "Catálogo" })).toHaveAttribute("href", "/catalog");
    expect(screen.getByRole("link", { name: "Calcular" })).toHaveAttribute("href", "/calculators");
  });
});
