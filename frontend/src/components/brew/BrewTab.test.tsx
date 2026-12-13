import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Batch, BatchLog, BatchReport, Recipe } from "../../api/types";
import { UnitsProvider } from "../../lib/units";
import { BrewTab } from "./BrewTab";

const recipe = {
  id: 7,
  name: "Pale do Quintal",
  equipment: { boil_time_min: 60 },
  hops: [{ name: "Magnum", quantity_g: 20 }, { name: "Cascade", quantity_g: 25 }],
  misc: [],
} as unknown as Recipe;

const batch = { id: 1, recipe_id: 7, number: 7, status: "brew_day" } as Batch;
const started = new Date(Date.now() - 32 * 60_000).toISOString();

const report = {
  tasting: { overall: null },
  incidents: [],
  brew: {
    steps: [
      { stage: "preparation", status: "done", started_at: "2025-11-28T10:00:00Z", completed_at: "2025-11-28T10:30:00Z" },
      { stage: "milling", status: "done", started_at: "2025-11-28T10:30:00Z", completed_at: "2025-11-28T10:45:00Z" },
      { stage: "mash", status: "done", started_at: "2025-11-28T10:45:00Z", completed_at: "2025-11-28T11:45:00Z" },
      { stage: "lautering", status: "done", started_at: "2025-11-28T11:45:00Z", completed_at: "2025-11-28T12:00:00Z" },
      { stage: "boil", status: "current", started_at: started },
      { stage: "chilling", status: "pending" },
      { stage: "pitching", status: "pending" },
    ],
    steps_done: 4,
    elapsed_seconds: 11100,
    boil: [
      { ingredient: "hop", index: 0, minute: 60, added_at: "2025-11-28T12:00:00Z" },
      { ingredient: "hop", index: 1, minute: 15 },
    ],
    pre_boil_volume_l: { planned: 28, actual: 28.4 },
    pre_boil_gravity: { planned: 1.041, actual: 1.041 },
    og: { planned: 1.049, actual: null },
    fermenter_volume_l: { planned: 23, actual: null },
    post_boil_volume_l: { planned: 24, actual: null },
    efficiency: 0.73,
    pending: ["post_boil", "original", "fermenter"],
    pitch: null,
  },
} as unknown as BatchReport;

const log: BatchLog = {
  steps: [],
  hop_additions: [],
  misc_additions: [],
  events: [],
  maturation: null,
  maturation_additions: [],
  incidents: [],
  measurements: [
    { id: 1, stage: "mash", taken_at: "2025-11-28T11:00:00Z", description: "pH da mostura", ph: 5.4 },
    { id: 2, stage: "lautering", taken_at: "2025-11-28T11:50:00Z", point: "pre_boil", description: "Pré-fervura", volume_l: 28.4, gravity: 1.041, gravity_unit: "sg" },
  ],
};

type Call = { method: string; path: string; body?: unknown };
let calls: Call[] = [];

function mockApi() {
  calls = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string, init?: RequestInit) => {
      const method = init?.method ?? "GET";
      const path = String(url).split("?")[0];
      calls.push({ method, path, body: typeof init?.body === "string" ? JSON.parse(init.body) : undefined });

      if (method === "GET" && path === "/api/batches/1/report") return Response.json(report);
      if (method === "GET" && path === "/api/batches/1/log") return Response.json(log);
      if (method === "POST" && path === "/api/batches/1/measurements") return Response.json({ id: 3 }, { status: 201 });
      if (path === "/api/batches/1/incidents") return Response.json({ id: 9 }, { status: 201 });
      if (path === "/api/batches/1/incidents/9/photos/upload") {
        return Response.json({ key: "batches/1/incidents/9/a.jpg", method: "PUT", url: "http://storage/a.jpg", headers: { "Content-Type": "image/jpeg" } });
      }
      if (path === "http://storage/a.jpg") return new Response(null, { status: 200 });
      if (path === "/api/batches/1/incidents/9/photos") return Response.json({ id: 1 }, { status: 201 });

      return new Response(null, { status: 204 });
    }),
  );
}

function renderTab(b: Batch | null = batch) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });

  return render(
    <QueryClientProvider client={client}>
      <UnitsProvider>
        <MemoryRouter><BrewTab recipe={recipe} batch={b ?? undefined} /></MemoryRouter>
      </UnitsProvider>
    </QueryClientProvider>,
  );
}

beforeEach(() => localStorage.clear());
afterEach(() => vi.unstubAllGlobals());

describe("BrewTab", () => {
  it("shows the steps, the timer, the boil schedule and planned vs. actual", async () => {
    mockApi();
    renderTab();

    const steps = await screen.findByRole("region", { name: "Dia de brassagem" });
    expect(steps).toHaveTextContent("4/7");
    expect(steps).toHaveTextContent("3h05");
    expect(screen.getByLabelText("Tempo da etapa")).toHaveTextContent("32:0");
    expect(screen.getByText("de 1h00")).toBeInTheDocument();

    const boil = screen.getByRole("list", { name: "Cronograma da fervura" });
    expect(boil).toHaveTextContent("Magnum · 20 g · amargor");
    expect(boil).toHaveTextContent("Cascade · 25 g · sabor");
    expect(boil).toHaveTextContent("em 45:00");

    const compare = screen.getByRole("region", { name: "Previsto × real" });
    expect(compare).toHaveTextContent("28,0 L");
    expect(compare).toHaveTextContent("28,4 L");
    expect(compare).toHaveTextContent("73 %");
    expect(screen.getByRole("region", { name: "A registrar depois" })).toHaveTextContent("OG real");
  });

  it("completes the step and starts the next", async () => {
    mockApi();
    renderTab();
    await userEvent.click(await screen.findByRole("button", { name: "Concluir etapa" }));

    await waitFor(() => expect(calls.filter((c) => c.method === "PUT")).toHaveLength(2));
    const [boil, chilling] = calls.filter((c) => c.method === "PUT");
    expect(boil.path).toBe("/api/batches/1/steps/boil");
    expect(boil.body).toMatchObject({ started_at: started });
    expect(boil.body).toHaveProperty("completed_at");
    expect(chilling.path).toBe("/api/batches/1/steps/chilling");
    expect(chilling.body).toHaveProperty("started_at");
  });

  it("ticks a hop as added", async () => {
    mockApi();
    renderTab();
    await userEvent.click(await screen.findByRole("checkbox", { name: /Cascade/ }));

    await waitFor(() => expect(calls.some((c) => c.method === "PUT" && c.path === "/api/batches/1/hop-additions/1")).toBe(true));
  });

  it("records a measurement in the API units", async () => {
    mockApi();
    renderTab();
    await userEvent.click(await screen.findByRole("button", { name: "Medição" }));

    const dialog = screen.getByRole("dialog", { name: "Nova medição" });
    await userEvent.selectOptions(within(dialog).getByLabelText("Ponto"), "original");
    await userEvent.type(within(dialog).getByLabelText("Gravidade"), "1,049");
    await userEvent.type(within(dialog).getByLabelText("Temperatura"), "22");
    await userEvent.click(within(dialog).getByRole("button", { name: "Salvar" }));

    await waitFor(() => expect(calls.some((c) => c.method === "POST" && c.path === "/api/batches/1/measurements")).toBe(true));
    const post = calls.find((c) => c.method === "POST" && c.path === "/api/batches/1/measurements");
    expect(post?.body).toMatchObject({ point: "original", description: "OG", gravity: 1.049, gravity_unit: "sg", temperature_c: 22 });
  });

  it("does not offer a point another measurement holds", async () => {
    mockApi();
    renderTab();
    await userEvent.click(await screen.findByRole("button", { name: "Medição" }));

    const option = within(screen.getByLabelText("Ponto")).getByRole("option", { name: /Pré-fervura/ });
    expect(option).toBeDisabled();
  });

  it("registers an incident and sends its photo through the presigned request", async () => {
    mockApi();
    renderTab();
    await userEvent.click(await screen.findByRole("button", { name: /Registrar ocorrência/ }));

    const dialog = screen.getByRole("dialog", { name: "Registrar ocorrência" });
    await userEvent.type(within(dialog).getByLabelText("Título"), "Boil-over");
    await userEvent.upload(within(dialog).getByLabelText("Fotos"), new File(["x"], "a.jpg", { type: "image/jpeg" }));
    await userEvent.click(within(dialog).getByRole("button", { name: "Salvar" }));

    await waitFor(() => expect(calls.some((c) => c.path === "/api/batches/1/incidents/9/photos")).toBe(true));
    const paths = calls.filter((c) => c.method !== "GET").map((c) => c.path);
    expect(paths).toEqual([
      "/api/batches/1/incidents",
      "/api/batches/1/incidents/9/photos/upload",
      "http://storage/a.jpg",
      "/api/batches/1/incidents/9/photos",
    ]);
  });

  it("starts the brew day of a planned batch", async () => {
    mockApi();
    renderTab({ ...batch, status: "planned" });
    await userEvent.click(await screen.findByRole("button", { name: "Iniciar brassagem" }));

    await waitFor(() => expect(calls.some((c) => c.method === "PUT" && c.path === "/api/batches/1")).toBe(true));
    expect(calls.find((c) => c.method === "PUT")?.body).toHaveProperty("brewed_on");
  });

  it("asks for a batch when the recipe has none", () => {
    mockApi();
    renderTab(null);

    expect(screen.getByText("Nenhum lote desta receita")).toBeInTheDocument();
  });
});

describe("BrewTab on mobile", () => {
  const phone = () =>
    vi.stubGlobal("matchMedia", (query: string) => ({ matches: true, media: query, addEventListener: () => {}, removeEventListener: () => {} }));

  it("shows the quick layout with the next addition", async () => {
    phone();
    mockApi();
    renderTab();

    expect(await screen.findByText(/etapa 5 de 7/)).toBeInTheDocument();
    expect(screen.getByLabelText("Tempo da etapa")).toHaveTextContent("32:0");
    expect(screen.getByText(/Cascade · 25 g/)).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: "Dia de brassagem" })).not.toBeInTheDocument();
  });

  it("ticks the next addition with Feito", async () => {
    phone();
    mockApi();
    renderTab();
    await userEvent.click(await screen.findByRole("button", { name: /^Feito/ }));

    await waitFor(() => expect(calls.some((c) => c.method === "PUT" && c.path === "/api/batches/1/hop-additions/1")).toBe(true));
  });

  it("sends a refractometer reading with volume and temperature", async () => {
    phone();
    mockApi();
    renderTab();
    await userEvent.click(await screen.findByRole("button", { name: /Nova medição/ }));

    await userEvent.type(screen.getByLabelText("Gravidade"), "10,7");
    await userEvent.selectOptions(screen.getByLabelText("Unidade da gravidade"), "brix");
    expect(screen.getByLabelText("SG corrigido")).toHaveTextContent("1,041");
    await userEvent.type(screen.getByLabelText("Volume"), "28,4");
    await userEvent.type(screen.getByLabelText("Temperatura"), "20");
    await userEvent.click(screen.getByRole("button", { name: "Salvar" }));

    await waitFor(() => expect(calls.some((c) => c.method === "POST" && c.path === "/api/batches/1/measurements")).toBe(true));
    const post = calls.find((c) => c.method === "POST" && c.path === "/api/batches/1/measurements");
    expect(post?.body).toMatchObject({ gravity: 10.7, gravity_unit: "brix", volume_l: 28.4, temperature_c: 20 });
  });
});
