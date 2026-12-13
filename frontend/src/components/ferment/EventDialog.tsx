import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import type { EventBody } from "../../api/client";
import type { EventRecord, Recipe } from "../../api/types";
import { fromLocalInput, toLocalInput } from "../../lib/datetime";
import { eventLabel, plannableKinds } from "../../lib/fermentation";
import type { UnitSystem } from "../../lib/format";
import { fromApiTemperature, parseDecimal, temperatureUnit, toApiTemperature } from "../../lib/measure";
import { Dialog } from "../Dialog";
import { ConfirmDelete } from "./ConfirmDelete";

const text = (n: number | undefined) => (n === undefined ? "" : String(Number(n.toFixed(1))).replace(".", ","));
const local = (iso?: string) => (iso ? toLocalInput(new Date(iso)) : "");

/** A new fermentation event or the edit of one: planned days Dn, and the real start and end. */
export function EventDialog({
  event,
  recipe,
  units,
  busy,
  failed,
  onSave,
  onDelete,
  onClose,
}: {
  event?: EventRecord;
  recipe: Recipe;
  units: UnitSystem;
  busy: boolean;
  failed: boolean;
  onSave: (body: EventBody) => void;
  onDelete?: () => void;
  onClose: () => void;
}) {
  const dryHops = recipe.hops.flatMap((h, index) => (h.application === "dry_hopping" ? [{ h, index }] : []));
  const [f, setF] = useState({
    kind: event?.kind ?? "krausen",
    start: String(event?.start_day ?? 0),
    end: String(event?.end_day ?? 0),
    startedAt: local(event?.started_at),
    endedAt: local(event?.ended_at),
    temperature: text(event?.temperature_c === undefined ? undefined : fromApiTemperature(event.temperature_c, units)),
    hop: String(event?.hop ?? dryHops[0]?.index ?? ""),
    description: event?.description ?? "",
  });
  const [invalid, setInvalid] = useState<string>();
  const set = (patch: Partial<typeof f>) => setF((prev) => ({ ...prev, ...patch }));
  const editable = event === undefined || event.kind !== "pitch";

  const submit = (e: React.FormEvent) => {
    e.preventDefault();

    const start = Number(f.start);
    const end = Number(f.end);
    const temperature = parseDecimal(f.temperature);

    if (!Number.isInteger(start) || !Number.isInteger(end) || start < 0 || end < start) {
      setInvalid("Informe os dias Dn: o fim não pode vir antes do início.");
      return;
    }

    if (f.temperature.trim() !== "" && Number.isNaN(temperature)) {
      setInvalid("Use só números na temperatura.");
      return;
    }

    const dryHop = f.kind === "dry_hop" && f.hop !== "" ? dryHops.find((d) => d.index === Number(f.hop)) : undefined;

    setInvalid(undefined);
    onSave({
      kind: f.kind,
      start_day: start,
      end_day: end,
      started_at: fromLocalInput(f.startedAt) || undefined,
      ended_at: fromLocalInput(f.endedAt) || undefined,
      description: f.description.trim(),
      temperature_c: Number.isNaN(temperature) ? undefined : toApiTemperature(temperature, units),
      hop: dryHop?.index,
      quantity_g: dryHop?.h.quantity_g,
    });
  };

  return (
    <Dialog open onClose={onClose} title={event ? `Editar ${eventLabel[event.kind].toLowerCase()}` : "Novo evento"}>
      <form onSubmit={submit}>
        <FieldGroup className="gap-3.5">
          <Field>
            <FieldLabel htmlFor="event-kind">Tipo</FieldLabel>
            <NativeSelect id="event-kind" className="w-full" value={f.kind} disabled={event !== undefined} onChange={(e) => set({ kind: e.target.value as typeof f.kind })}>
              {(event ? [event.kind] : plannableKinds).map((k) => <option key={k} value={k}>{eventLabel[k]}</option>)}
            </NativeSelect>
          </Field>
          <div className="flex gap-3">
            <Field>
              <FieldLabel htmlFor="event-start">Do dia (Dn)</FieldLabel>
              <Input id="event-start" inputMode="numeric" value={f.start} onChange={(e) => set({ start: e.target.value })} />
            </Field>
            <Field>
              <FieldLabel htmlFor="event-end">Ao dia (Dn)</FieldLabel>
              <Input id="event-end" inputMode="numeric" value={f.end} onChange={(e) => set({ end: e.target.value })} />
            </Field>
            <Field>
              <FieldLabel htmlFor="event-temp">Temp. ({temperatureUnit(units)})</FieldLabel>
              <Input id="event-temp" inputMode="decimal" value={f.temperature} onChange={(e) => set({ temperature: e.target.value })} />
            </Field>
          </div>
          {f.kind === "dry_hop" && (
            <Field>
              <FieldLabel htmlFor="event-hop">Lúpulo da receita</FieldLabel>
              <NativeSelect id="event-hop" className="w-full" value={f.hop} onChange={(e) => set({ hop: e.target.value })}>
                {dryHops.length === 0 && <option value="">Nenhum dry hop na receita</option>}
                {dryHops.map(({ h, index }) => <option key={index} value={index}>{h.name} · {h.quantity_g} g</option>)}
              </NativeSelect>
            </Field>
          )}
          <div className="flex gap-3">
            <Field>
              <FieldLabel htmlFor="event-started">Entrada (real)</FieldLabel>
              <Input id="event-started" type="datetime-local" value={f.startedAt} onChange={(e) => set({ startedAt: e.target.value })} />
            </Field>
            <Field>
              <FieldLabel htmlFor="event-ended">Saída (real)</FieldLabel>
              <Input id="event-ended" type="datetime-local" value={f.endedAt} onChange={(e) => set({ endedAt: e.target.value })} />
            </Field>
          </div>
          <Field>
            <FieldLabel htmlFor="event-description">Descrição</FieldLabel>
            <Input id="event-description" value={f.description} placeholder="Ex.: Subir para 21 °C" onChange={(e) => set({ description: e.target.value })} />
          </Field>
          {(invalid || failed) && <p role="alert" className="text-sm text-destructive">{invalid ?? "Não foi possível salvar o evento."}</p>}
          <div className="flex items-center gap-2">
            {onDelete && editable && (
              <ConfirmDelete title="Excluir evento?" description="O evento sai da linha do tempo. Isso não pode ser desfeito." confirm="Excluir" busy={busy} onConfirm={onDelete}>
                <Button type="button" variant="ghost" className="mr-auto text-destructive hover:text-destructive">Excluir evento</Button>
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
