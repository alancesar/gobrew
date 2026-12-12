import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it } from "vitest";
import { MobileTabBar } from "./MobileTabBar";

describe("MobileTabBar", () => {
  it("links Receitas and disables what comes in later waves", () => {
    render(<MemoryRouter><MobileTabBar /></MemoryRouter>);

    expect(screen.getByRole("link", { name: "Receitas" })).toHaveAttribute("href", "/");
    expect(screen.getByRole("button", { name: "Nova receita" })).toBeDisabled();
    expect(screen.getByText("Lotes").closest("[aria-disabled]")).not.toBeNull();
  });
});
