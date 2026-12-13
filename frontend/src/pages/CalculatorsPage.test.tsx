import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { UnitsProvider } from "../lib/units";
import { CalculatorsPage } from "./CalculatorsPage";

function renderPage(path: string, answer: (url: string) => Response) {
  const fetchMock = vi.fn(async (url: string) => answer(String(url)));
  vi.stubGlobal("fetch", fetchMock);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });

  render(
    <QueryClientProvider client={client}>
      <UnitsProvider>
        <MemoryRouter initialEntries={[path]}><CalculatorsPage /></MemoryRouter>
      </UnitsProvider>
    </QueryClientProvider>,
  );

  return fetchMock;
}

const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status });

const sent = (fetchMock: ReturnType<typeof vi.fn>, path: string) => {
  const call = fetchMock.mock.calls.find(([url]) => url === path);

  return call ? JSON.parse((call[1] as RequestInit).body as string) : undefined;
};

beforeEach(() => localStorage.clear());
afterEach(() => vi.unstubAllGlobals());

describe("CalculatorsPage", () => {
  it("calculates the alcohol of two gravities", async () => {
    const fetchMock = renderPage("/calculators", (url) =>
      url === "/api/calculators/alcohol" ? json({ abv: 0.0525, abw: 0.041, attenuation: 0.8 }) : json([]),
    );
    const user = userEvent.setup();

    expect(screen.getByRole("button", { name: "Calcular" })).toBeDisabled();
    await user.type(screen.getByLabelText("Densidade inicial (OG)"), "1,050");
    await user.type(screen.getByLabelText("Densidade final (FG)"), "1,010");
    await user.click(screen.getByRole("button", { name: "Calcular" }));

    expect(await screen.findByText("5,3 %")).toBeInTheDocument();
    expect(sent(fetchMock, "/api/calculators/alcohol")).toEqual({ og: 1.05, fg: 1.01, gravity_unit: "sg" });
  });

  it("shows the message of a rejected calculation", async () => {
    renderPage("/calculators?tab=refratometro", (url) =>
      url === "/api/calculators/refractometer" ? json({ error: "og_brix must be positive" }, 400) : json([]),
    );
    const user = userEvent.setup();

    await user.type(screen.getByLabelText("Leitura inicial"), "12");
    await user.click(screen.getByRole("button", { name: "Calcular" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("og_brix must be positive");
  });

  it("sends the pressure of the imperial system in bar", async () => {
    localStorage.setItem("gobrew.units", "imperial");
    const fetchMock = renderPage("/calculators?tab=carbonatacao", (url) =>
      url === "/api/calculators/carbonation/forced" ? json({ volumes_co2: 2.5 }) : json([]),
    );
    const user = userEvent.setup();

    await user.type(screen.getByLabelText("Pressão do regulador"), "14,5");
    await user.type(screen.getByLabelText("Temperatura da cerveja"), "37,4");
    await user.click(screen.getByRole("button", { name: "Calcular" }));

    expect(await screen.findByText("2,50 vol")).toBeInTheDocument();
    const body = sent(fetchMock, "/api/calculators/carbonation/forced");
    expect(body.pressure_bar).toBeCloseTo(1, 2);
    expect(body.temperature_c).toBeCloseTo(3, 1);
  });

  it("sends a grist row picked from the catalog to the color calculator", async () => {
    const fetchMock = renderPage("/calculators?tab=cor", (url) => {
      if (url.startsWith("/api/catalog/fermentables"))
        return json([{ slug: "pilsen", name: "Pilsen", category: "Grain", type: "Base", color_lovibond: 1.6, ppg: 37 }]);
      if (url === "/api/calculators/color") return json({ color: { srm: 3.5, ebc: 6.9, hex: "#F3D96A" } });

      return json([]);
    });
    const user = userEvent.setup();

    await user.type(screen.getByLabelText("Volume do lote"), "20");
    await user.type(screen.getByLabelText("Buscar fermentável no catálogo"), "pil");
    await user.click(await screen.findByRole("button", { name: "Pilsen" }));
    const row = screen.getByRole("group", { name: "Fermentável 1" });
    await user.type(within(row).getByLabelText("Quantidade (g)"), "4500");
    await user.click(screen.getByRole("button", { name: "Calcular" }));

    expect(await screen.findByText("6,9")).toBeInTheDocument();
    expect(sent(fetchMock, "/api/calculators/color")).toEqual({
      batch_size_l: 20,
      fermentables: [{ category: "Grain", quantity_g: 4500, color_lovibond: 1.6, ppg: 37, late_addition: false }],
    });
  });
});
