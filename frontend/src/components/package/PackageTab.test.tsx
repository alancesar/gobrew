import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Batch, BatchLog, BatchReport, Recipe } from "../../api/types";
import { UnitsProvider } from "../../lib/units";
import { PackageTab } from "./PackageTab";

const recipe = { id: 7, name: "Pale do Quintal", stats: { color: { hex: "#C98A2B" } } } as unknown as Recipe;

const batch = { id: 1, recipe_id: 7, number: 7, status: "conditioning", packaged_on: "2026-12-12" } as Batch;

const reading = (day: number, sg: number) => ({
  id: day,
  stage: "fermentation",
  taken_at: new Date(Date.UTC(2026, 11, day - 2, 12)).toISOString(),
  description: "",
  gravity: sg,
  gravity_unit: "sg",
  day,
  sg,
});

const report = {
  fermentation: {
    readings: [reading(11, 1.011), reading(14, 1.011)],
    stability: { previous: reading(11, 1.011), latest: reading(14, 1.011), stable: true },
    final_gravity: { planned: 1.012, actual: 1.011 },
  },
  carbonation: {
    style_target: { min: 2.2, max: 2.7 },
    carbonation: { method: "forced", pressure_bar: 0.83, temperature_c: 4, elevation_m: 760, target_volumes: null, volume_l: null, days: 7 },
    volumes: 2.4,
    verdict: "within",
    elevation_m: 760,
    temperature_c: 4,
    volume_l: null,
    residual_co2: null,
    priming_sugar_g: null,
  },
  packaging: {
    packaged_on: "2026-12-12",
    day: 14,
    packaging: { keg_volume_l: 19, bottle_count: 6, bottle_size_l: 0.6, losses_l: null, label: "PQ-07" },
    bottle_volume_l: 3.6,
    total_volume_l: 22.6,
    losses_l: 0.9,
  },
  conditioning: {
    status: "current",
    started_day: 14,
    conditioning: { days: 7, temperature_c: 4, notes: "Servir gelada" },
    days: 7,
    temperature_c: 4,
    ready_on: "2026-12-19",
    ready_day: 21,
    ended_day: null,
    elapsed_days: 3,
    remaining_days: 4,
    progress: 0.43,
  },
  result: {
    og: { planned: 1.05, actual: 1.051 },
    fg: { planned: 1.012, actual: 1.011 },
    abv: { planned: 0.051, actual: 0.053 },
    abw: { planned: 0.04, actual: 0.042 },
    attenuation: { planned: 0.76, actual: 0.78 },
  },
  tasting: {
    tasted_on: "2027-01-02",
    day: 35,
    days_after_packaging: 21,
    tasting: { appearance: 5, aroma: 4, flavor: 4.5, body: 4, carbonation: 4, overall: null, impressions: "Cítrico e floral", next_time: "Subir o dry hop" },
    overall: 4.3,
  },
} as unknown as BatchReport;

const log = { steps: [], hop_additions: [], misc_additions: [], measurements: [], events: [], maturation: null, maturation_additions: [], incidents: [] } as BatchLog;

type Call = { method: string; path: string; body?: Record<string, unknown> };
let calls: Call[] = [];

function mockApi(data: BatchReport = report, overrides: Record<string, () => Response> = {}) {
  calls = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string, init?: RequestInit) => {
      const method = init?.method ?? "GET";
      const path = String(url).split("?")[0];
      calls.push({ method, path, body: typeof init?.body === "string" ? JSON.parse(init.body) : undefined });

      const hit = overrides[`${method} ${path}`];
      if (hit) return hit();
      if (method === "GET" && path === "/api/batches/1/report") return Response.json(data);
      if (method === "GET" && path === "/api/batches/1/log") return Response.json(log);
      if (method === "POST" && path === "/api/batches/1/measurements") return Response.json({ id: 9 }, { status: 201 });
      if (method === "PUT" && path === "/api/batches/1") return Response.json(batch);

      return new Response(null, { status: 204 });
    }),
  );
}

function renderTab(b?: Batch) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });

  return render(
    <QueryClientProvider client={client}>
      <UnitsProvider>
        <MemoryRouter><PackageTab recipe={recipe} batch={b} /></MemoryRouter>
      </UnitsProvider>
    </QueryClientProvider>,
  );
}

const put = (path: string) => calls.find((c) => c.method === "PUT" && c.path === path);

beforeEach(() => localStorage.clear());
afterEach(() => vi.unstubAllGlobals());

describe("PackageTab", () => {
  it("asks for a batch, and waits for the fermentation", () => {
    mockApi();
    const { unmount } = renderTab();
    expect(screen.getByText("Nenhum lote desta receita")).toBeInTheDocument();
    unmount();

    renderTab({ ...batch, status: "planned" });
    expect(screen.getByText("O envase vem depois da fermentação")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Ir para a brassagem" })).toHaveAttribute("href", "/?tab=brassagem");
  });

  it("shows every step of a tasted batch", async () => {
    mockApi();
    renderTab(batch);

    const end = await screen.findByRole("region", { name: "Confirmar o fim da fermentação" });
    expect(end).toHaveTextContent("Estável");
    expect(end).toHaveTextContent("D11");
    expect(end).toHaveTextContent("FG registrada");
    expect(end).toHaveTextContent("1,011");

    const carbonation = screen.getByRole("region", { name: "Carbonatar" });
    expect(carbonation).toHaveTextContent("Alvo do estilo: 2,20 – 2,70 vol de CO₂");
    expect(within(carbonation).getByLabelText("Pressão no regulador")).toHaveValue("0,83");
    expect(carbonation).toHaveTextContent("2,40");
    expect(carbonation).toHaveTextContent("no estilo");

    const result = screen.getByRole("region", { name: "Resultado do lote" });
    expect(result).toHaveTextContent("5,3");
    expect(result).toHaveTextContent("previsto 5,1 % · +0,2 pp");
    expect(result).toHaveTextContent("51 → 11");

    const packaging = screen.getByRole("region", { name: "Envasar" });
    expect(packaging).toHaveTextContent("12 dez 2026");
    expect(packaging).toHaveTextContent("19,0 L");
    expect(packaging).toHaveTextContent("Garrafas 600 ml");
    expect(packaging).toHaveTextContent("6 un · 3,6 L");
    expect(packaging).toHaveTextContent("0,9 L");
    expect(packaging).toHaveTextContent("PQ-07");

    const conditioning = screen.getByRole("region", { name: "Condicionamento" });
    expect(conditioning).toHaveTextContent("em andamento");
    expect(conditioning).toHaveTextContent("7 dias · 4 °C · pronto em 19 dez · faltam 4 dias");
    expect(within(conditioning).getByRole("button", { name: "Concluir lote" })).toBeInTheDocument();

    const tasting = screen.getByRole("region", { name: "Degustação" });
    expect(tasting).toHaveTextContent("2 jan · 3 semanas após o envase");
    expect(tasting).toHaveTextContent("4,3");
    expect(within(tasting).getByRole("img", { name: "4,5 de 5" })).toBeInTheDocument();
    expect(tasting).toHaveTextContent("Cítrico e floral");
    expect(tasting).toHaveTextContent("Subir o dry hop");
  });

  it("saves a forced carbonation in bar, °C and meters", async () => {
    mockApi();
    renderTab(batch);

    const card = await screen.findByRole("region", { name: "Carbonatar" });
    const pressure = within(card).getByLabelText("Pressão no regulador");
    await userEvent.clear(pressure);
    await userEvent.type(pressure, "0,9");
    await userEvent.click(within(card).getByRole("button", { name: "Salvar carbonatação" }));

    await waitFor(() => expect(put("/api/batches/1/carbonation")).toBeDefined());
    expect(put("/api/batches/1/carbonation")!.body).toEqual({ method: "forced", pressure_bar: 0.9, temperature_c: 4, elevation_m: 760, days: 7 });
  });

  it("saves a bottle priming with a sugar, leaving the fallbacks out", async () => {
    mockApi();
    renderTab(batch);

    const card = await screen.findByRole("region", { name: "Carbonatar" });
    await userEvent.click(within(card).getByRole("tab", { name: "Garrafa · priming" }));
    await userEvent.type(within(card).getByLabelText("CO₂ alvo"), "2,4");
    await userEvent.selectOptions(within(card).getByLabelText("Açúcar"), "dextrose");
    const days = within(card).getByLabelText("Tempo");
    await userEvent.clear(days);
    await userEvent.type(days, "14");
    await userEvent.click(within(card).getByRole("button", { name: "Salvar carbonatação" }));

    await waitFor(() => expect(put("/api/batches/1/carbonation")).toBeDefined());
    expect(put("/api/batches/1/carbonation")!.body).toEqual({ method: "priming", target_volumes: 2.4, sugar: "dextrose", days: 14 });
  });

  it("asks for the pressure of a forced carbonation", async () => {
    mockApi({ ...report, carbonation: { ...report.carbonation!, carbonation: null, volumes: null } });
    renderTab(batch);

    const card = await screen.findByRole("region", { name: "Carbonatar" });
    await userEvent.click(within(card).getByRole("button", { name: "Salvar carbonatação" }));

    expect(await within(card).findByRole("alert")).toHaveTextContent("Informe a pressão e a temperatura da cerveja.");
    expect(calls.some((c) => c.method === "PUT")).toBe(false);
  });

  it("converts the carbonation fields when imperial", async () => {
    localStorage.setItem("gobrew.units", "imperial");
    mockApi();
    renderTab(batch);

    const card = await screen.findByRole("region", { name: "Carbonatar" });
    expect(within(card).getByLabelText("Pressão no regulador")).toHaveValue("12,04");
    expect(within(card).getByLabelText("Temperatura da cerveja")).toHaveValue("39,2");
    expect(within(card).getByLabelText("Altitude")).toHaveValue("2493");
  });

  it("packages the batch: the date goes to the batch, the rest to the packaging, losses left out", async () => {
    mockApi({ ...report, packaging: { ...report.packaging!, packaged_on: undefined, packaging: null, losses_l: null } });
    renderTab({ ...batch, packaged_on: undefined, status: "fermenting" });

    await userEvent.click(await screen.findByRole("button", { name: "Envasar" }));
    const dialog = await screen.findByRole("dialog", { name: "Envasar" });
    await userEvent.type(within(dialog).getByLabelText("Barril (opcional)"), "19");
    await userEvent.type(within(dialog).getByLabelText("Garrafas"), "6");
    await userEvent.type(within(dialog).getByLabelText("Tamanho"), "600");
    await userEvent.click(within(dialog).getByRole("button", { name: "Salvar" }));

    await waitFor(() => expect(put("/api/batches/1/packaging")).toBeDefined());
    expect(put("/api/batches/1")!.body).toHaveProperty("packaged_on");
    expect(put("/api/batches/1/packaging")!.body).toEqual({ keg_volume_l: 19, bottle_count: 6, bottle_size_l: 0.6 });
  });

  it("keeps a typed zero as the losses", async () => {
    mockApi();
    renderTab(batch);

    const packaging = await screen.findByRole("region", { name: "Envasar" });
    await userEvent.click(within(packaging).getByRole("button", { name: "Editar" }));
    const dialog = await screen.findByRole("dialog", { name: "Editar envase" });
    await userEvent.type(within(dialog).getByLabelText("Perdas (vazio = calculado)"), "0");
    await userEvent.click(within(dialog).getByRole("button", { name: "Salvar" }));

    await waitFor(() => expect(put("/api/batches/1/packaging")).toBeDefined());
    expect(put("/api/batches/1/packaging")!.body).toMatchObject({ losses_l: 0, bottle_count: 6, bottle_size_l: 0.6, label: "PQ-07" });
    expect(put("/api/batches/1")).toBeUndefined();
  });

  it("completes the batch today", async () => {
    mockApi();
    renderTab(batch);

    await userEvent.click(await screen.findByRole("button", { name: "Concluir lote" }));

    await waitFor(() => expect(put("/api/batches/1")).toBeDefined());
    expect(put("/api/batches/1")!.body).toMatchObject({ recipe_id: 7, packaged_on: "2026-12-12" });
    expect(put("/api/batches/1")!.body).toHaveProperty("completed_on");
  });

  it("records the final gravity as the final point", async () => {
    mockApi({ ...report, fermentation: { ...report.fermentation!, final_gravity: { planned: 1.012, actual: null } } });
    renderTab(batch);

    await userEvent.click(await screen.findByRole("button", { name: "Registrar FG" }));
    const dialog = await screen.findByRole("dialog", { name: "Nova medição" });
    await userEvent.type(within(dialog).getByLabelText("Gravidade"), "1,011");
    await userEvent.click(within(dialog).getByRole("button", { name: "Salvar" }));

    await waitFor(() => expect(calls.some((c) => c.method === "POST")).toBe(true));
    expect(calls.find((c) => c.method === "POST")!.body).toMatchObject({ stage: "fermentation", point: "final", gravity: 1.011 });
  });

  it("saves a tasting, leaving the overall mark out when blank", async () => {
    mockApi({ ...report, tasting: { tasted_on: undefined, day: null, days_after_packaging: null, tasting: null, overall: null } as unknown as BatchReport["tasting"] });
    renderTab(batch);

    await userEvent.click(await screen.findByRole("button", { name: "Avaliar" }));
    const dialog = await screen.findByRole("dialog", { name: "Avaliar a cerveja" });
    await userEvent.type(within(dialog).getByLabelText("Aroma"), "4");
    await userEvent.type(within(dialog).getByLabelText("Sabor"), "4,5");
    await userEvent.type(within(dialog).getByLabelText("Impressões"), "Seca");
    await userEvent.click(within(dialog).getByRole("button", { name: "Salvar" }));

    await waitFor(() => expect(put("/api/batches/1/tasting")).toBeDefined());
    const body = put("/api/batches/1/tasting")!.body!;
    expect(body).toMatchObject({ aroma: 4, flavor: 4.5, impressions: "Seca" });
    expect(body).not.toHaveProperty("overall");
    expect(body).not.toHaveProperty("appearance");
  });

  it("rejects a score above 5", async () => {
    mockApi();
    renderTab(batch);

    const tasting = await screen.findByRole("region", { name: "Degustação" });
    await userEvent.click(within(tasting).getByRole("button", { name: "Editar" }));
    const dialog = await screen.findByRole("dialog", { name: "Editar degustação" });
    const aroma = within(dialog).getByLabelText("Aroma");
    await userEvent.clear(aroma);
    await userEvent.type(aroma, "6");
    await userEvent.click(within(dialog).getByRole("button", { name: "Salvar" }));

    expect(await within(dialog).findByRole("alert")).toHaveTextContent("As notas vão de 0 a 5.");
    expect(put("/api/batches/1/tasting")).toBeUndefined();
  });

  it("shows the error and tries again", async () => {
    mockApi(report, { "GET /api/batches/1/report": () => new Response("boom", { status: 500 }) });
    renderTab(batch);

    expect(await screen.findByText("Não foi possível carregar o envase.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeInTheDocument();
  });
});
