import { Link } from "react-router-dom";
import type { Batch } from "../api/types";
import { AppShell } from "../components/AppShell";
import { StatusBadge } from "../components/StatusBadge";
import { formatDay } from "../lib/format";
import { useBatches, useRecipeList } from "../lib/queries";

const groups: [Batch["status"], string][] = [
  ["brew_day", "Brassagem hoje"],
  ["fermenting", "Fermentando"],
  ["conditioning", "Condicionando"],
  ["planned", "Planejados"],
  ["completed", "Concluídos"],
];

export function BatchesPage() {
  const list = useRecipeList("", "", "");
  const batches = useBatches();
  const names = new Map(list.everyRow.flatMap(({ recipe }) => [[recipe.id, recipe] as const]));

  return (
    <AppShell active={list.active}>
      <h1 className="text-3xl font-semibold tracking-[-0.03em] lg:text-5xl">Lotes</h1>
      {batches.isPending ? (
        <p className="mt-6 text-muted-foreground">Carregando…</p>
      ) : batches.error ? (
        <p role="alert" className="mt-6 text-destructive">Não foi possível carregar os lotes.</p>
      ) : batches.data.length === 0 ? (
        <p className="mt-6 text-muted-foreground">Nenhum lote ainda. Crie um a partir de uma receita.</p>
      ) : (
        groups.map(([status, title]) => {
          const rows = batches.data.filter((b) => b.status === status).sort((a, b) => b.id - a.id);
          if (rows.length === 0) return null;

          return (
            <section key={status} className="mt-8">
              <h2 className="mb-2 text-[11px] font-medium uppercase tracking-[0.06em] text-muted-foreground">{title} · {rows.length}</h2>
              <ul className="overflow-hidden rounded-xl border border-border">
                {rows.map((b) => (
                  <li key={b.id} className="flex items-center gap-4 border-b border-border px-5 py-3 last:border-0">
                    <span className="w-10 font-mono font-medium">#{String(b.number).padStart(2, "0")}</span>
                    <Link to={`/recipes/${b.recipe_id}`} className="flex-1 font-medium hover:underline">
                      {names.get(b.recipe_id)?.name ?? `Receita ${b.recipe_id}`}
                    </Link>
                    <StatusBadge batch={b} />
                    <span className="w-16 text-right text-muted-foreground">{b.brewed_on ? formatDay(b.brewed_on) : b.planned_on ? `~${formatDay(b.planned_on)}` : "—"}</span>
                  </li>
                ))}
              </ul>
            </section>
          );
        })
      )}
    </AppShell>
  );
}
