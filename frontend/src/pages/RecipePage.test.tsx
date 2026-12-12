import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Batch, Recipe } from "../api/types";
import { UnitsProvider } from "../lib/units";
import { RecipePage } from "./RecipePage";

const recipe = {
  id: 7,
  origin_id: 7,
  version: 1,
  name: "Pale do Quintal",
  style: {
    id: "18B", slug: "american-pale-ale", name: "American Pale Ale", category: "18",
    og: { min: 1.045, max: 1.06 }, fg: { min: 1.01, max: 1.015 },
    bitterness: { min: 30, max: 50 }, alcohol_by_volume: { min: 0.045, max: 0.062 },
  },
  equipment: {
    id: 1, name: "Panela única 40 L", batch_size_l: 23, pre_boil_volume_l: 28,
    efficiency: 0.72, boil_time_min: 60, bitterness_method: "tinseth",
  },
  fermentables: [
    { name: "Pale Ale", category: "base", quantity_g: 4500, color_lovibond: 3, ppg: 37, late_addition: false },
  ],
  hops: [
    { name: "Magnum", quantity_g: 20, alpha_acids: 0.12, form: "pellet", application: "boil", duration: 60 },
  ],
  misc: [],
  yeast: {
    name: "SafAle US-05", form: "dry", attenuation_min: 0.75, attenuation_max: 0.8,
    temperature_min_c: 15, temperature_max_c: 22, flocculation: "medium",
  },
  notes: "",
  stats: {
    post_boil_gravity: 1.049, pre_boil_gravity: 1.041, og: 1.049, fg: 1.011, abv: 0.051,
    abw: 0, attenuation: 0.77, ibu: 34.4, ibu_per_hop: [34.4],
    color: { srm: 8, ebc: 15.8, hex: "#e0a030" }, bu_gu: 0.7,
    contributions: [{ points: 100, gravity_units: 43.2, weight_share: 1, points_share: 1 }],
    style: { og: "within", fg: "within", bitterness: "within", color: "within", alcohol_by_volume: "within", in_style: true },
  },
} as unknown as Recipe;

const batches: Batch[] = [{ id: 1, recipe_id: 7, number: 1, status: "completed" }];

function mockApi(routes: Record<string, unknown>, status = 200) {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string) => {
      const path = String(url).split("?")[0];
      const body = routes[path];
      if (body === undefined) return new Response("not found", { status: 404 });

      return new Response(JSON.stringify(body), { status });
    }),
  );
}

function renderPage(path = "/recipes/7") {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });

  return render(
    <QueryClientProvider client={client}>
      <UnitsProvider>
        <MemoryRouter initialEntries={[path]}>
          <Routes><Route path="/recipes/:id" element={<RecipePage />} /></Routes>
        </MemoryRouter>
      </UnitsProvider>
    </QueryClientProvider>,
  );
}

const routes = {
  "/api/recipes/7": recipe,
  "/api/recipes": [recipe],
  "/api/recipes/7/versions": [recipe],
  "/api/recipes/7/batches": batches,
  "/api/batches": batches,
  "/api/batches/1/report": { tasting: { overall: null } },
  "/api/calculators/ibu": { ibu: 34.4, per_hop: [34.4], bu_gu: 0.7 },
};

beforeEach(() => localStorage.clear());
afterEach(() => vi.unstubAllGlobals());

describe("RecipePage", () => {
  it("shows the vitals against the style and the ingredients", async () => {
    mockApi(routes);
    renderPage();

    expect(await screen.findByRole("heading", { name: "Pale do Quintal" })).toBeInTheDocument();
    const vitals = screen.getByRole("region", { name: "Estatísticas" });
    expect(vitals).toHaveTextContent("1,049");
    expect(vitals).toHaveTextContent("1,045 – 1,060");
    expect(vitals).toHaveTextContent("4,5 – 6,2");
    expect(screen.getByRole("region", { name: "Fermentáveis" })).toHaveTextContent("4,50 kg");
    expect(screen.getByRole("region", { name: "Lúpulos" })).toHaveTextContent("34,4");
  });

  it("warns that saving a recipe with batches creates a version", async () => {
    mockApi(routes);
    renderPage();

    expect(await screen.findByText(/salvar uma alteração cria a v2/)).toBeInTheDocument();
  });

  it("lists the batches in the Lotes tab", async () => {
    mockApi(routes);
    renderPage();
    await userEvent.click(await screen.findByRole("button", { name: /Lotes/ }));

    expect(await screen.findByText("#01")).toBeInTheDocument();
    expect(screen.getByText("Concluído")).toBeInTheDocument();
  });

  it("shows the not found state", async () => {
    mockApi({ "/api/recipes": [] });
    renderPage();

    expect(await screen.findByText("Receita não encontrada.")).toBeInTheDocument();
  });

  it("shows the imperial units when chosen", async () => {
    localStorage.setItem("gobrew.units", "imperial");
    mockApi(routes);
    renderPage();

    await waitFor(() => expect(screen.getByRole("region", { name: "Fermentáveis" })).toHaveTextContent("lb"));
  });
});
