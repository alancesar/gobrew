import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import type { ConditioningBody } from "../../api/client";
import type { ConditioningReport } from "../../api/types";
import type { UnitSystem } from "../../lib/format";
import { fromApiTemperature, temperatureUnit, toApiTemperature } from "../../lib/measure";
import { fieldText, optionalNumber } from "../../lib/packaging";
import { Dialog } from "../Dialog";
import { ConfirmDelete } from "../ferment/ConfirmDelete";
import { UnitField } from "./UnitField";

/** The conditioning: duration, temperature, the day it ended and notes. */
export function ConditioningDialog({
  report,
  units,
  busy,
  failed,
  onSave,
  onDelete,
  onClose,
}: {
  report: ConditioningReport;
  units: UnitSystem;
  busy: boolean;
  failed: boolean;
  onSave: (body: ConditioningBody) => void;
  onDelete: () => void;
  onClose: () => void;
}) {
  const c = report.conditioning;
  const [f, setF] = useState(() => ({
    days: c?.days ? String(c.days) : "",
    temperature: fieldText(c?.temperature_c == null ? null : fromApiTemperature(c.temperature_c, units), 1),
    endedOn: c?.ended_on ?? "",
    notes: c?.notes ?? "",
  }));
  const [invalid, setInvalid] = useState<string>();
  const set = (patch: Partial<typeof f>) => setF((prev) => ({ ...prev, ...patch }));

  const submit = (e: React.FormEvent) => {
    e.preventDefault();

    const days = f.days.trim() === "" ? 0 : Number(f.days);
    const temperature = optionalNumber(f.temperature);

    if (!Number.isInteger(days) || days < 0 || (temperature !== undefined && Number.isNaN(temperature))) {
      setInvalid("Use só números, e dias inteiros.");
      return;
    }

    setInvalid(undefined);
    onSave({
      days,
      temperature_c: temperature === undefined ? undefined : toApiTemperature(temperature, units),
      ended_on: f.endedOn || undefined,
      notes: f.notes.trim() || undefined,
    });
  };

  return (
    <Dialog open onClose={onClose} title={c ? "Editar condicionamento" : "Condicionamento"}>
      <form onSubmit={submit} className="flex flex-col gap-4">
        <FieldGroup className="gap-3.5">
          <div className="grid grid-cols-2 gap-3">
            <UnitField id="cond-days" label="Duração" unit="dias" inputMode="numeric" value={f.days} placeholder={report.days ? String(report.days) : undefined} onChange={(days) => set({ days })} />
            <UnitField
              id="cond-temperature"
              label="Temperatura"
              unit={temperatureUnit(units)}
              value={f.temperature}
              placeholder={report.temperature_c === null ? undefined : fieldText(fromApiTemperature(report.temperature_c, units), 1)}
              onChange={(temperature) => set({ temperature })}
            />
          </div>
          <Field>
            <FieldLabel htmlFor="cond-end">Fim (real)</FieldLabel>
            <Input id="cond-end" type="date" value={f.endedOn} onChange={(e) => set({ endedOn: e.target.value })} />
          </Field>
          <Field>
            <FieldLabel htmlFor="cond-notes">Notas</FieldLabel>
            <Textarea id="cond-notes" rows={3} value={f.notes} onChange={(e) => set({ notes: e.target.value })} />
          </Field>
          {(invalid || failed) && <p role="alert" className="text-sm text-destructive">{invalid ?? "Não foi possível salvar o condicionamento."}</p>}
        </FieldGroup>
        <div className="flex items-center gap-2">
          {c && (
            <ConfirmDelete title="Remover o condicionamento?" description="Duração, temperatura e notas serão apagadas. Isso não pode ser desfeito." confirm="Remover" busy={busy} onConfirm={onDelete}>
              <Button type="button" variant="ghost" className="mr-auto text-destructive hover:text-destructive">Remover</Button>
            </ConfirmDelete>
          )}
          <Button type="button" variant="outline" className="ml-auto" onClick={onClose}>Cancelar</Button>
          <Button type="submit" disabled={busy}>Salvar</Button>
        </div>
      </form>
    </Dialog>
  );
}
