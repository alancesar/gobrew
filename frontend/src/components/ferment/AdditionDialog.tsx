import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import type { MaturationAdditionBody } from "../../api/client";
import type { MaturationAddition, Recipe } from "../../api/types";
import { fromLocalInput, toLocalInput } from "../../lib/datetime";
import { parseDecimal } from "../../lib/measure";
import { Dialog } from "../Dialog";
import { ConfirmDelete } from "./ConfirmDelete";

const local = (iso?: string) => (iso ? toLocalInput(new Date(iso)) : "");

/** An ingredient added during maturation: one of the recipe's, or any other. */
export function AdditionDialog({
  addition,
  recipe,
  busy,
  failed,
  onSave,
  onDelete,
  onClose,
}: {
  addition?: MaturationAddition;
  recipe: Recipe;
  busy: boolean;
  failed: boolean;
  onSave: (body: MaturationAdditionBody) => void;
  onDelete?: () => void;
  onClose: () => void;
}) {
  const planned = recipe.misc.flatMap((m, index) => (m.use === "secondary" ? [{ m, index }] : []));
  const [f, setF] = useState({
    misc: addition?.misc === undefined ? "" : String(addition.misc),
    name: addition?.name ?? "",
    amount: addition?.amount ? String(addition.amount).replace(".", ",") : "",
    unit: addition?.unit ?? "g",
    addedAt: local(addition?.added_at) || toLocalInput(new Date()),
    removedAt: local(addition?.removed_at),
    notes: addition?.notes ?? "",
  });
  const [invalid, setInvalid] = useState<string>();
  const set = (patch: Partial<typeof f>) => setF((prev) => ({ ...prev, ...patch }));
  const fromRecipe = f.misc !== "";

  const submit = (e: React.FormEvent) => {
    e.preventDefault();

    const addedAt = fromLocalInput(f.addedAt);
    const amount = parseDecimal(f.amount);

    if (!addedAt) {
      setInvalid("Informe quando entrou.");
      return;
    }

    if (!fromRecipe && (f.name.trim() === "" || Number.isNaN(amount) || amount <= 0)) {
      setInvalid("Informe o nome e a quantidade.");
      return;
    }

    setInvalid(undefined);
    onSave(
      fromRecipe
        ? { misc: Number(f.misc), added_at: addedAt, removed_at: fromLocalInput(f.removedAt) || undefined, notes: f.notes.trim() || undefined }
        : { name: f.name.trim(), amount, unit: f.unit, added_at: addedAt, removed_at: fromLocalInput(f.removedAt) || undefined, notes: f.notes.trim() || undefined },
    );
  };

  return (
    <Dialog open onClose={onClose} title={addition ? "Editar adição" : "Nova adição"}>
      <form onSubmit={submit}>
        <FieldGroup className="gap-3.5">
          <Field>
            <FieldLabel htmlFor="add-misc">Ingrediente</FieldLabel>
            <NativeSelect id="add-misc" className="w-full" value={f.misc} onChange={(e) => set({ misc: e.target.value })}>
              <option value="">Outro ingrediente</option>
              {planned.map(({ m, index }) => <option key={index} value={index}>{m.name} (da receita)</option>)}
            </NativeSelect>
          </Field>
          {!fromRecipe && (
            <div className="flex gap-3">
              <Field className="flex-[2]">
                <FieldLabel htmlFor="add-name">Nome</FieldLabel>
                <Input id="add-name" value={f.name} placeholder="Ex.: Café, baunilha, framboesa" onChange={(e) => set({ name: e.target.value })} />
              </Field>
              <Field>
                <FieldLabel htmlFor="add-amount">Qtd.</FieldLabel>
                <Input id="add-amount" inputMode="decimal" value={f.amount} onChange={(e) => set({ amount: e.target.value })} />
              </Field>
              <Field>
                <FieldLabel htmlFor="add-unit">Unid.</FieldLabel>
                <NativeSelect id="add-unit" className="w-full" value={f.unit} onChange={(e) => set({ unit: e.target.value })}>
                  <option value="g">g</option>
                  <option value="ml">ml</option>
                  <option value="item">item</option>
                </NativeSelect>
              </Field>
            </div>
          )}
          <div className="flex gap-3">
            <Field>
              <FieldLabel htmlFor="add-in">Entrada</FieldLabel>
              <Input id="add-in" type="datetime-local" value={f.addedAt} onChange={(e) => set({ addedAt: e.target.value })} />
            </Field>
            <Field>
              <FieldLabel htmlFor="add-out">Saída</FieldLabel>
              <Input id="add-out" type="datetime-local" value={f.removedAt} onChange={(e) => set({ removedAt: e.target.value })} />
            </Field>
          </div>
          <Field>
            <FieldLabel htmlFor="add-notes">Notas</FieldLabel>
            <Input id="add-notes" value={f.notes} onChange={(e) => set({ notes: e.target.value })} />
          </Field>
          {(invalid || failed) && <p role="alert" className="text-sm text-destructive">{invalid ?? "Não foi possível salvar a adição."}</p>}
          <div className="flex items-center gap-2">
            {onDelete && (
              <ConfirmDelete title="Excluir adição?" description="Isso não pode ser desfeito." confirm="Excluir" busy={busy} onConfirm={onDelete}>
                <Button type="button" variant="ghost" className="mr-auto text-destructive hover:text-destructive">Excluir adição</Button>
              </ConfirmDelete>
            )}
            <Button type="button" variant="outline" className="ml-auto" onClick={onClose}>Cancelar</Button>
            <Button type="submit" disabled={busy}>Salvar</Button>
          </div>
        </FieldGroup>
      </form>
    </Dialog>
  );
}
