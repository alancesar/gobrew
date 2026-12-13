import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Batch, BatchLog, BatchReport, Recipe } from "../../api/types";
import { UnitsProvider } from "../../lib/units";
import { FermentTab } from "./FermentTab";

const recipe = {
  id: 7,
  name: "Pale do Quintal",
  hops: [{ name: "Magnum", quantity_g: 20, application: "boil" }, { name: "Cascade", quantity_g: 50, application: "dry_hopping" }],
  misc: [],
  yeast: { name: "SafAle US-05" },
} as unknown as Recipe;

const batch = { id: 1, recipe_id: 7, number: 7, status: "fermenting", day: 5 } as Batch;

const reading = (id: number, day: number, brix: number, sg: number, note = "") => ({
  id,
  stage: "fermentation",
  taken_at: new Date(Date.UTC(2025, 10, 28 + day, 8, 10)).toISOString(),
  description: note,
  gravity: brix,
  gravity_unit: "brix",
  temperature_c: 19,
  day,
  sg,
});

const report = {
  tasting: { overall: null },
  incidents: [
    { id: 4, stage: "fermentation", occurred_at: "2025-11-30T10:00:00Z", title: "Blow-off transbordou", description: "mangueira trocada", severity: "high", photos: [{ id: 1 }], day: 2 },
    { id: 5, stage: "boil", occurred_at: "2025-11-28T10:00:00Z", title: "Boil-over", description: "", severity: "low", photos: [], day: 0 },
  ],
  brew: { og: { planned: 1.05, actual: 1.051 } },
  fermentation: {
    readings: [reading(1, 4, 7.2, 1.015), reading(2, 5, 7.0, 1.014, "Krausen baixando")],
    gravity: 1.014,
    attenuation: { planned: 0.77, actual: 0.73 },
    alcohol: { planned: 0.051, actual: 0.05 },
    temperature_c: 19,
    target_temperature_c: { min: 18, max: 20 },
    in_range: true,
    projection: { final_gravity: 1.012, points: [{ day: 0, gravity: 1.051 }, { day: 5, gravity: 1.015 }, { day: 10, gravity: 1.012 }] },
    events: [
      { id: 1, kind: "pitch", start_day: 0, end_day: 0, description: "", quantity_g: 11.5, hydrated: true, status: "done", started_day: 0, ended_day: 0 },
      { id: 5, kind: "dry_hop", start_day: 7, end_day: 11, description: "", hop: 1, quantity_g: 50, status: "pending", started_day: null, ended_day: null },
    ],
    stability: { previous: null, latest: null, stable: false },
    final_gravity: { planned: 1.012, actual: null },
  },
  maturation: { active: false, status: "pending", maturation: null, additions: [], readings: [], ph_readings: [], days: 0 },
} as unknown as BatchReport;

const log: BatchLog = {
  steps: [],
  hop_additions: [],
  misc_additions: [],
  measurements: [],
  events: [
    { id: 1, kind: "pitch", start_day: 0, end_day: 0, description: "", quantity_g: 11.5, hydrated: true },
    { id: 5, kind: "dry_hop", start_day: 7, end_day: 11, description: "", hop: 1, quantity_g: 50 },
  ],
  maturation: null,
  maturation_additions: [],
  incidents: [],
};

type Call = { method: string; path: string; body?: Record<string, unknown> };
let calls: Call[] = [];

function mockApi(overrides: Record<string, () => Response> = {}) {
  calls = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string, init?: RequestInit) => {
      const method = init?.method ?? "GET";
      const path = String(url).split("?")[0];
      calls.push({ method, path, body: typeof init?.body === "string" ? JSON.parse(init.body) : undefined });

      const hit = overrides[`${method} ${path}`];
      if (hit) return hit();
      if (method === "GET" && path === "/api/batches/1/report") return Response.json(report);
      if (method === "GET" && path === "/api/batches/1/log") return Response.json(log);
      if (method === "POST" && path === "/api/batches/1/measurements") return Response.json({ id: 9 }, { status: 201 });

      return new Response(null, { status: 204 });
    }),
  );
}

function renderTab(b?: Batch) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });

  return render(
    <QueryClientProvider client={client}>
      <UnitsProvider>
        <MemoryRouter><FermentTab recipe={recipe} batch={b} /></MemoryRouter>
      </UnitsProvider>
    </QueryClientProvider>,
  );
}

beforeEach(() => localStorage.clear());
afterEach(() => vi.unstubAllGlobals());

describe("FermentTab", () => {
  it("asks for a batch, and waits for the brew day", () => {
    mockApi();
    const { unmount } = renderTab();
    expect(screen.getByText("Nenhum lote desta receita")).toBeInTheDocument();
    unmount();

    renderTab({ ...batch, status: "brew_day" });
    expect(screen.getByText("A fermentação começa depois da brassagem")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Ir para a brassagem" })).toHaveAttribute("href", "/?tab=brassagem");
  });

  it("shows the figures against the plan, the readings, the events and the incidents", async () => {
    mockApi();
    renderTab(batch);

    expect(await screen.findByText("Gravidade hoje")).toBeInTheDocument();
    expect(screen.getByText("Gravidade hoje").parentElement).toHaveTextContent("1,014");
    expect(screen.getByText(/7,0 °Bx corrigido · OG 1,051/)).toBeInTheDocument();
    expect(screen.getByText("73 %")).toBeInTheDocument();
    expect(screen.getByText("esperado 77 %")).toBeInTheDocument();
    expect(screen.getByText("5,0 %")).toBeInTheDocument();
    expect(screen.getByText("previsto 5,1 %")).toBeInTheDocument();
    expect(screen.getByText(/no alvo · 18–20 °C/)).toBeInTheDocument();

    const readings = screen.getByRole("region", { name: "Leituras" });
    const rows = within(readings).getAllByRole("row");
    expect(rows[1]).toHaveTextContent("D5");
    expect(rows[1]).toHaveTextContent("Krausen baixando");
    expect(rows[2]).toHaveTextContent("D4");

    const events = screen.getByRole("region", { name: "Eventos" });
    expect(events).toHaveTextContent("Inoculação");
    expect(events).toHaveTextContent("SafAle US-05 · 12 g · hidratado");
    expect(events).toHaveTextContent("D7–D11");
    expect(events).toHaveTextContent("Cascade 50 g");

    const incidents = screen.getByRole("region", { name: "Ocorrências" });
    expect(incidents).toHaveTextContent("Blow-off transbordou");
    expect(incidents).toHaveTextContent("1 foto");
    expect(incidents).not.toHaveTextContent("Boil-over");
  });

  it("records the start of an event now", async () => {
    mockApi();
    renderTab(batch);
    await userEvent.click(await screen.findByRole("button", { name: "Registrar entrada" }));

    await waitFor(() => expect(calls.some((c) => c.method === "PUT")).toBe(true));
    const put = calls.find((c) => c.method === "PUT")!;
    expect(put.path).toBe("/api/batches/1/events/5");
    expect(put.body).toMatchObject({ kind: "dry_hop", start_day: 7, end_day: 11, hop: 1, quantity_g: 50 });
    expect(put.body).toHaveProperty("started_at");
  });

  it("adds a reading in the fermentation stage", async () => {
    mockApi();
    renderTab(batch);
    await userEvent.click(await screen.findByRole("button", { name: "Nova leitura" }));

    const dialog = await screen.findByRole("dialog", { name: "Nova medição" });
    await userEvent.type(within(dialog).getByLabelText("Gravidade"), "1,012");
    await userEvent.click(within(dialog).getByRole("button", { name: "Salvar" }));

    await waitFor(() => expect(calls.some((c) => c.method === "POST")).toBe(true));
    expect(calls.find((c) => c.method === "POST")!.body).toMatchObject({ stage: "fermentation", gravity: 1.012, gravity_unit: "sg" });
  });

  it("sets up the optional maturation", async () => {
    mockApi();
    renderTab(batch);
    await userEvent.click(await screen.findByRole("button", { name: "Adicionar etapa de maturação" }));

    const sheet = await screen.findByRole("dialog", { name: "Adicionar etapa de maturação" });
    await userEvent.type(within(sheet).getByLabelText("Duração (dias)"), "30");
    await userEvent.click(within(sheet).getByRole("button", { name: "Salvar" }));

    await waitFor(() => expect(calls.some((c) => c.method === "PUT")).toBe(true));
    const put = calls.find((c) => c.method === "PUT")!;
    expect(put.path).toBe("/api/batches/1/maturation");
    expect(put.body).toMatchObject({ vessel: "secondary", days: 30 });
  });

  it("shows the additions of a maturation whose step is not set yet", async () => {
    const withAdditions = {
      ...report,
      maturation: {
        ...report.maturation,
        active: true,
        additions: [{ id: 4, misc: 0, added_at: "2025-12-02T10:00:00Z", resolved_name: "Oak", resolved_amount: 20, resolved_unit: "g", added_day: 11, removed_day: null, contact_days: 0 }],
      },
    };
    mockApi({ "GET /api/batches/1/report": () => Response.json(withAdditions) });
    renderTab(batch);

    const card = await screen.findByRole("region", { name: "Maturação" });
    expect(card).toHaveTextContent("Oak");
    expect(card).toHaveTextContent("20 g");
    expect(within(card).getByRole("button", { name: "Definir etapa" })).toBeInTheDocument();
  });

  it("shows the error and tries again", async () => {
    mockApi({ "GET /api/batches/1/report": () => new Response("boom", { status: 500 }) });
    renderTab(batch);

    expect(await screen.findByText("Não foi possível carregar a fermentação.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeInTheDocument();
  });
});
