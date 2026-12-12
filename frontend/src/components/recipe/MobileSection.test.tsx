import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MobileSection } from "./MobileSection";

const viewport = (mobile: boolean) =>
  vi.stubGlobal("matchMedia", (query: string) => ({
    matches: mobile,
    media: query,
    addEventListener: () => {},
    removeEventListener: () => {},
  }));

afterEach(() => vi.unstubAllGlobals());

describe("MobileSection", () => {
  it("shows the card itself on desktop", () => {
    viewport(false);
    render(<MobileSection title="Lúpulos" summary="Magnum × 3"><p>cartão</p></MobileSection>);

    expect(screen.getByText("cartão")).toBeInTheDocument();
    expect(screen.queryByText("Magnum × 3")).not.toBeInTheDocument();
  });

  it("shows a summary row on mobile that opens the card", async () => {
    viewport(true);
    render(<MobileSection title="Lúpulos" summary="Magnum × 3"><p>cartão</p></MobileSection>);

    expect(screen.getByText("Magnum × 3")).toBeInTheDocument();
    expect(screen.queryByText("cartão")).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: /Lúpulos/ }));

    expect(screen.getByText("cartão")).toBeInTheDocument();
  });
});
