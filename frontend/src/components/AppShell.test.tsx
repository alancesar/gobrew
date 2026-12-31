import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it } from "vitest";
import { UnitsProvider } from "../lib/units";
import { AppShell } from "./AppShell";

describe("AppShell", () => {
  it("shows the app's name and no user, since the app has no accounts", () => {
    render(
      <MemoryRouter>
        <UnitsProvider>
          <AppShell active={[]}>conteúdo</AppShell>
        </UnitsProvider>
      </MemoryRouter>,
    );

    expect(screen.getByText("gobrew")).toBeInTheDocument();
    expect(screen.getByText("conteúdo")).toBeInTheDocument();
    expect(screen.queryByText("Alan Cesar")).not.toBeInTheDocument();
  });
});
