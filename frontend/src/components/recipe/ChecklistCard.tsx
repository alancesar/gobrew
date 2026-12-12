import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { api, type BatchBody } from "../../api/client";
import type { Batch } from "../../api/types";
import { formatMoney, parseDecimal } from "../../lib/measure";

const labels: Record<string, string> = {
  recipe: "Receita e metas definidas",
  ingredients: "Ingredientes comprados",
  starter: "Levedura: starter pronto",
  cost: "Registrar custo estimado",
};

const label = (item: string) => labels[item] ?? item;

/** The body that stores b as it is, so a PUT changes only what is edited. */
export function batchBody(b: Batch): BatchBody {
  return {
    recipe_id: b.recipe_id,
    planned_on: b.planned_on,
    brewed_on: b.brewed_on,
    packaged_on: b.packaged_on,
    completed_on: b.completed_on,
    notes: b.notes,
    ingredients_bought: b.ingredients_bought,
    starter_ready: b.starter_ready,
    estimated_cost_cents: b.estimated_cost_cents,
    wort_correction: b.wort_correction,
  };
}

export function ChecklistCard({ batch }: { batch: Batch }) {
  const client = useQueryClient();
  const [cost, setCost] = useState(batch.estimated_cost_cents ? String(batch.estimated_cost_cents / 100).replace(".", ",") : "");
  const save = useMutation({
    mutationFn: (patch: Partial<BatchBody>) => api.updateBatch(batch.id, { ...batchBody(batch), ...patch }),
    onSuccess: () => client.invalidateQueries(),
  });
  const checklist = batch.checklist;

  if (!checklist) return null;

  const patches: Record<string, Partial<BatchBody> | undefined> = {
    ingredients: { ingredients_bought: !batch.ingredients_bought },
    starter: { starter_ready: !batch.starter_ready },
  };

  return (
    <section className="rounded-xl border border-border p-5" aria-label="Antes da brassagem">
      <div className="mb-3 flex items-center justify-between">
        <h2 className="text-base font-semibold">Antes da brassagem</h2>
        <span className="font-mono text-xs text-muted-foreground">{checklist.done} de {checklist.total}</span>
      </div>
      <ul className="flex flex-col gap-2.5">
        {checklist.items.map((c) => {
          const patch = patches[c.item];
          const manual = patch !== undefined && !c.not_needed;
          const text = c.not_needed ? `${label(c.item)} (dispensado)` : label(c.item);

          return (
            <li key={c.item} className="flex items-center gap-2.5">
              <input
                type="checkbox"
                checked={c.done}
                disabled={!manual || save.isPending}
                onChange={() => patch && save.mutate(patch)}
                aria-label={text}
                className="size-4 accent-foreground"
              />
              <span className={c.done ? "text-muted-foreground line-through" : ""}>{text}</span>
              {c.item === "cost" && (
                <input
                  aria-label="Custo estimado em reais"
                  inputMode="decimal"
                  placeholder="R$ 0,00"
                  value={cost}
                  onChange={(e) => setCost(e.target.value)}
                  onBlur={() => {
                    const n = parseDecimal(cost);
                    if (!Number.isNaN(n) && Math.round(n * 100) !== (batch.estimated_cost_cents ?? 0)) {
                      save.mutate({ estimated_cost_cents: Math.round(n * 100) });
                    }
                  }}
                  className="ml-auto h-7 w-24 rounded-md border border-input px-2 text-right font-mono text-[13px] outline-none"
                />
              )}
            </li>
          );
        })}
      </ul>
      {batch.estimated_cost_cents ? (
        <p className="mt-3 text-xs text-muted-foreground">Custo estimado: {formatMoney(batch.estimated_cost_cents)}</p>
      ) : null}
    </section>
  );
}
