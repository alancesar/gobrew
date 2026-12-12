import { Download, LayoutGrid, List, Plus, Search } from "lucide-react";
import { useEffect, useState } from "react";
import type { BatchStatus } from "../api/types";
import { AppShell } from "../components/AppShell";
import { ActiveBatchCards } from "../components/ActiveBatchCards";
import { MobileRecipeList } from "../components/MobileRecipeList";
import { RecipeGrid } from "../components/RecipeGrid";
import { RecipeTable } from "../components/RecipeTable";
import { UnitToggle } from "../components/UnitToggle";
import { useActiveReports, useRecipeList, useStyles } from "../lib/queries";
import { sortRecent, summary } from "../lib/recipes";

const statuses: [BatchStatus, string][] = [
  ["planned", "Planejado"],
  ["brew_day", "Brassagem hoje"],
  ["fermenting", "Fermentando"],
  ["conditioning", "Condicionando"],
  ["completed", "Concluído"],
];

const filter =
  "h-9 rounded-md border border-dashed border-ring bg-background px-3 text-sm font-medium";

const chip = (active: boolean) =>
  `h-8 rounded-full border px-3 text-[13px] font-medium ${
    active ? "border-primary bg-primary-soft text-primary" : "border-dashed border-ring bg-background"
  }`;

function useDebounced(value: string, ms = 250) {
  const [v, setV] = useState(value);
  useEffect(() => {
    const t = setTimeout(() => setV(value), ms);
    return () => clearTimeout(t);
  }, [value, ms]);
  return v;
}

export function RecipesPage() {
  const [search, setSearch] = useState("");
  const [style, setStyle] = useState("");
  const [status, setStatus] = useState<BatchStatus | "">("");
  const [view, setView] = useState<"list" | "grid">("list");

  const q = useDebounced(search.trim());
  const { everyRow, active, batches, rows, tastings, loading, error } = useRecipeList(q, style, status);
  const styles = useStyles();
  const counts = summary(everyRow, batches);
  const reports = useActiveReports(active);

  return (
    <AppShell active={active}>
      <div className="lg:hidden">
        <div className="flex items-center justify-between gap-3 pb-3.5">
          <h1 className="text-2xl font-semibold leading-10 tracking-[-0.025em]">Receitas</h1>
          <div className="flex items-center gap-2">
            <UnitToggle />
            <span className="grid size-9 place-items-center rounded-full bg-primary-soft text-[13px] font-semibold text-primary">
              AC
            </span>
          </div>
        </div>
        <label className="flex h-10 items-center gap-2 rounded-[10px] bg-muted px-3">
          <Search className="size-4 shrink-0 text-muted-foreground" />
          <input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Buscar receita ou estilo"
            aria-label="Buscar receita ou estilo"
            className="w-full bg-transparent text-[15px] outline-none placeholder:text-muted-foreground"
          />
        </label>
        <div className="mt-3.5 flex gap-2 pb-4">
          <select aria-label="Estilo" value={style} onChange={(e) => setStyle(e.target.value)} className={chip(!!style)}>
            <option value="">Estilo ▾</option>
            {styles.data?.map((s) => (
              <option key={s.slug} value={s.slug}>{s.id} · {s.name}</option>
            ))}
          </select>
          <select
            aria-label="Status"
            value={status}
            onChange={(e) => setStatus(e.target.value as BatchStatus | "")}
            className={chip(!!status)}
          >
            <option value="">Status ▾</option>
            {statuses.map(([v, l]) => (
              <option key={v} value={v}>{l}</option>
            ))}
          </select>
        </div>

        <ActiveBatchCards active={active} reports={reports} />

        {error ? (
          <p role="alert" className="py-16 text-center font-semibold text-destructive">
            Não foi possível carregar as receitas.
          </p>
        ) : loading ? (
          <p className="py-16 text-center text-muted-foreground">Carregando…</p>
        ) : rows.length === 0 ? (
          <div className="flex flex-col items-center gap-1.5 px-8 py-16 text-center">
            <p className="text-[15px] font-semibold">Nenhuma receita encontrada.</p>
            <p className="text-[13px] text-muted-foreground">Tente outro nome, estilo ou ingrediente.</p>
          </div>
        ) : (
          <>
            <div className="flex justify-between pb-1.5 text-xs text-muted-foreground">
              <h2 className="text-[11px] font-medium uppercase leading-[14px] tracking-[0.06em]">
                Todas · {rows.length}
              </h2>
              <span>Recentes ▾</span>
            </div>
            <MobileRecipeList rows={sortRecent(rows)} tastings={tastings} />
          </>
        )}
      </div>

      <div className="hidden lg:block">
      <div className="flex items-end justify-between">
        <div>
          <h1 className="text-5xl font-semibold tracking-[-0.03em]">Receitas</h1>
          <p className="mt-2 text-[15px] text-muted-foreground">
            {counts.recipes} {counts.recipes === 1 ? "receita" : "receitas"} ·{" "}
            {counts.batches} {counts.batches === 1 ? "lote brassado" : "lotes brassados"} ·{" "}
            {counts.active} em andamento
          </p>
        </div>
        <div className="flex gap-3">
          <button
            type="button"
            disabled
            title="Importação de BeerXML chega na onda 10"
            className="flex h-10 items-center gap-2 rounded-md border border-border px-4 font-medium opacity-60"
          >
            <Download className="size-4" /> Importar BeerXML
          </button>
          <button
            type="button"
            disabled
            title="Nova receita chega na onda 3"
            className="flex h-10 items-center gap-2 rounded-md bg-primary px-4 font-medium text-primary-foreground opacity-60"
          >
            <Plus className="size-4" /> Nova receita
          </button>
        </div>
      </div>

      <div className="mt-8 flex items-center gap-2">
        <label className="flex h-9 w-80 items-center gap-2 rounded-md border border-input px-3">
          <Search className="size-4 text-muted-foreground" />
          <input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Buscar receita, estilo ou ingrediente…"
            className="w-full bg-transparent outline-none placeholder:text-muted-foreground"
          />
        </label>
        <select aria-label="Estilo" value={style} onChange={(e) => setStyle(e.target.value)} className={filter}>
          <option value="">Estilo</option>
          {styles.data?.map((s) => (
            <option key={s.slug} value={s.slug}>{s.id} · {s.name}</option>
          ))}
        </select>
        <select
          aria-label="Status"
          value={status}
          onChange={(e) => setStatus(e.target.value as BatchStatus | "")}
          className={filter}
        >
          <option value="">Status</option>
          {statuses.map(([v, l]) => (
            <option key={v} value={v}>{l}</option>
          ))}
        </select>
        <div className="ml-auto flex rounded-md bg-muted p-0.5">
          {([["list", List, "Lista"], ["grid", LayoutGrid, "Grade"]] as const).map(([v, Icon, label]) => (
            <button
              key={v}
              type="button"
              aria-label={label}
              aria-pressed={view === v}
              onClick={() => setView(v)}
              className={`grid size-8 place-items-center rounded ${view === v ? "bg-background shadow-sm" : "text-muted-foreground"}`}
            >
              <Icon className="size-4" />
            </button>
          ))}
        </div>
      </div>

      <div className="mt-4">
        {error ? (
          <p role="alert" className="text-destructive">Não foi possível carregar as receitas.</p>
        ) : loading ? (
          <p className="text-muted-foreground">Carregando…</p>
        ) : rows.length === 0 ? (
          <p className="text-muted-foreground">Nenhuma receita encontrada.</p>
        ) : view === "list" ? (
          <RecipeTable rows={rows} tastings={tastings} />
        ) : (
          <RecipeGrid rows={rows} tastings={tastings} />
        )}
      </div>
      </div>
    </AppShell>
  );
}
