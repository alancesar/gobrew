import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { api } from "../../api/client";
import type { Batch } from "../../api/types";
import { formatDay } from "../../lib/format";
import { parseDecimal } from "../../lib/measure";
import { useIsMobile } from "../../lib/useIsMobile";
import { buttonGhost, buttonPrimary, Dialog, Field } from "../Dialog";
import { StatusBadge } from "../StatusBadge";
import { Input } from "../ui/input";

/** The batches of a recipe, newest first. */
export function BatchList({ batches, versionOf }: { batches: Batch[]; versionOf?: Map<number, number> }) {
  const mobile = useIsMobile();

  if (batches.length === 0) {
    return (
      <div className="flex flex-col items-center gap-1.5 rounded-xl border border-border py-16 text-center">
        <p className="font-semibold">Nenhum lote ainda.</p>
        <p className="text-[13px] text-muted-foreground">Use “Novo lote” para planejar a primeira brassagem.</p>
      </div>
    );
  }

  if (mobile) {
      return (
      <ul className="flex flex-col gap-3">
        {[...batches].sort((a, b) => b.id - a.id).map((b) => (
          <li key={b.id} className="flex items-center gap-3 rounded-xl border border-border px-4 py-3">
            <span className="font-mono font-medium">#{String(b.number).padStart(2, "0")}</span>
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
              <StatusBadge batch={b} />
              <span className="text-xs text-muted-foreground">
                {b.brewed_on ? formatDay(b.brewed_on) : b.planned_on ? `~${formatDay(b.planned_on)}` : "—"}
                {versionOf && ` · v${versionOf.get(b.recipe_id) ?? 1}`}
              </span>
            </span>
          </li>
        ))}
      </ul>
      );
  }

  return (
    <div className="overflow-hidden rounded-xl border border-border">
      <table className="w-full border-collapse">
        <thead>
          <tr className="bg-muted text-left text-xs text-muted-foreground">
            <th className="px-5 py-2.5 font-medium">Lote</th>
            <th className="py-2.5 font-medium">Status</th>
            <th className="py-2.5 font-medium">Brassagem</th>
            {versionOf && <th className="py-2.5 font-medium">Versão</th>}
            <th className="px-5 py-2.5 font-medium" />
          </tr>
        </thead>
        <tbody>
          {[...batches].sort((a, b) => b.id - a.id).map((b) => (
            <tr key={b.id} className="border-t border-border">
              <td className="px-5 py-3 font-mono font-medium">#{String(b.number).padStart(2, "0")}</td>
              <td><StatusBadge batch={b} /></td>
              <td className="text-muted-foreground">
                {b.brewed_on ? formatDay(b.brewed_on) : b.planned_on ? `~${formatDay(b.planned_on)}` : "—"}
              </td>
              {versionOf && <td className="font-mono text-xs text-muted-foreground">v{versionOf.get(b.recipe_id) ?? 1}</td>}
              <td className="px-5 text-right text-[13px] text-muted-foreground" title="O diário chega nas ondas 5 a 8">Abrir diário →</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export function NewBatchDialog({
  recipeID,
  recipeName,
  nextNumber,
  onClose,
}: {
  recipeID: number;
  recipeName: string;
  nextNumber: number;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const [planned, setPlanned] = useState("");
  const [cost, setCost] = useState("");
  const create = useMutation({
    mutationFn: () => {
      const n = parseDecimal(cost);

      return api.createBatch({
        recipe_id: recipeID,
        planned_on: planned || undefined,
        estimated_cost_cents: Number.isNaN(n) ? undefined : Math.round(n * 100),
      });
    },
    onSuccess: async () => {
      await client.invalidateQueries();
      onClose();
    },
  });

  return (
    <Dialog open onClose={onClose} title={`Novo lote · ${recipeName}`}>
      <p className="text-[13px] text-muted-foreground">Será o lote #{String(nextNumber).padStart(2, "0")} desta versão da receita.</p>
      <form className="flex flex-col gap-3.5" onSubmit={(e) => { e.preventDefault(); create.mutate(); }}>
        <Field label="Data planejada">
          <Input type="date" value={planned} onChange={(e) => setPlanned(e.target.value)} />
        </Field>
        <Field label="Custo estimado (R$)">
          <Input className="font-mono" inputMode="decimal" placeholder="186,40" value={cost} onChange={(e) => setCost(e.target.value)} />
        </Field>
        {create.isError && <p role="alert" className="text-sm text-destructive">Não foi possível criar o lote.</p>}
        <div className="flex justify-end gap-2">
          <button type="button" className={buttonGhost} onClick={onClose}>Cancelar</button>
          <button type="submit" className={buttonPrimary} disabled={create.isPending}>Criar lote</button>
        </div>
      </form>
    </Dialog>
  );
}
