import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { UnitsProvider } from "../lib/units";
import { CatalogPage } from "./CatalogPage";

const tumbler = { slug: "tumbler", name: "Tumbler", default: false };
const shaker = { slug: "shaker", name: "Shaker", default: true };

const styles = [
  { id: "24A", slug: "witbier", name: "Witbier", category: "24", glassware: tumbler,
    color: { min: { srm: 2, ebc: 4, hex: "#fff" }, max: { srm: 4, ebc: 8, hex: "#fff" } } },
  { id: "01A", slug: "american-light-lager", name: "American Light Lager", category: "1", glassware: shaker },
];

const hops = [
  { slug: "cascade", name: "Cascade", country: "USA", purposes: ["aroma"], alpha_acids: { min: 0.049, max: 0.089 } },
  { slug: "magnum", name: "Magnum", country: "Germany", purposes: ["bittering"], alpha_acids: { min: 0.12, max: 0.14 } },
];

const routes: Record<string, unknown> = {
  "/api/catalog/glassware": [tumbler, shaker, { slug: "seidel", name: "Seidel", default: false }],
  "/api/catalog/styles": styles,
  "/api/catalog/hops": hops,
  "/api/catalog/hops/cascade": { ...hops[0], description: "Floral e cítrico." },
  "/api/recipes": [],
  "/api/batches": [],
};

function renderPage(path: string) {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string) => {
      const body = routes[String(url).split("?")[0]];

      return body === undefined ? new Response("not found", { status: 404 }) : new Response(JSON.stringify(body));
    }),
  );
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });

  return render(
    <QueryClientProvider client={client}>
      <UnitsProvider>
        <MemoryRouter initialEntries={[path]}><CatalogPage /></MemoryRouter>
      </UnitsProvider>
    </QueryClientProvider>,
  );
}

beforeEach(() => localStorage.clear());
afterEach(() => vi.unstubAllGlobals());

describe("CatalogPage", () => {
  it("lists each glass with its styles, the spare glasses and the default one", async () => {
    renderPage("/catalog");

    const tumblerCard = await screen.findByRole("listitem", { name: "Tumbler" });
    expect(tumblerCard).toHaveTextContent("1 estilo");
    expect(tumblerCard).toHaveTextContent("24A Witbier");
    expect(screen.getByRole("listitem", { name: "Seidel" })).toHaveTextContent("sem estilo");
    expect(screen.getByRole("region", { name: "Copo padrão" })).toHaveTextContent("American Light Lager");
    expect(screen.getByRole("heading", { name: "A cerveja muda com o EBC calculado" })).toBeInTheDocument();
  });

  it("searches a catalog, filters it and opens the sheet of an entry", async () => {
    const user = userEvent.setup();
    renderPage("/catalog?tab=lupulos");

    const list = await screen.findByText("Cascade");
    expect(list).toBeInTheDocument();
    expect(screen.getByText("Magnum")).toBeInTheDocument();

    await user.selectOptions(screen.getByLabelText("Finalidade"), "bittering");
    expect(screen.queryByText("Cascade")).not.toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText("Finalidade"), "");

    await user.click(screen.getByText("Cascade"));
    const sheet = await screen.findByRole("dialog");
    expect(await within(sheet).findByText("Floral e cítrico.")).toBeInTheDocument();
  });
});
