import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import type { TastingBody } from "../../api/client";
import type { TastingReport } from "../../api/types";
import { today } from "../../lib/datetime";
import { fieldText, optionalNumber, scoreCriteria } from "../../lib/packaging";
import { Dialog } from "../Dialog";
import { ConfirmDelete } from "../ferment/ConfirmDelete";

const inRange = (n: number | undefined) => n === undefined || (!Number.isNaN(n) && n >= 0 && n <= 5);

/** The tasting: a date, a score from 0 to 5 per criterion, an optional overall mark and notes. */
export function TastingDialog({
  report,
  busy,
  failed,
  onSave,
  onDelete,
  onClose,
}: {
  report: TastingReport;
  busy: boolean;
  failed: boolean;
  onSave: (body: TastingBody) => void;
  onDelete: () => void;
  onClose: () => void;
}) {
  const t = report.tasting;
  const [f, setF] = useState(() => ({
    tastedOn: t?.tasted_on ?? report.tasted_on ?? today(),
    appearance: fieldText(t?.appearance, 1),
    aroma: fieldText(t?.aroma, 1),
    flavor: fieldText(t?.flavor, 1),
    body: fieldText(t?.body, 1),
    carbonation: fieldText(t?.carbonation, 1),
    overall: fieldText(t?.overall, 1),
    impressions: t?.impressions ?? "",
    nextTime: t?.next_time ?? "",
  }));
  const [invalid, setInvalid] = useState<string>();
  const set = (patch: Partial<typeof f>) => setF((prev) => ({ ...prev, ...patch }));

  const submit = (e: React.FormEvent) => {
    e.preventDefault();

    const scores = Object.fromEntries(scoreCriteria.map(({ key }) => [key, optionalNumber(f[key])])) as Record<(typeof scoreCriteria)[number]["key"], number | undefined>;
    const overall = optionalNumber(f.overall);

    if (![...Object.values(scores), overall].every(inRange)) {
      setInvalid("As notas vão de 0 a 5.");
      return;
    }

    setInvalid(undefined);
    onSave({
      tasted_on: f.tastedOn || undefined,
      ...scores,
      overall,
      impressions: f.impressions.trim() || undefined,
      next_time: f.nextTime.trim() || undefined,
    });
  };

  return (
    <Dialog open onClose={onClose} title={t ? "Editar degustação" : "Avaliar a cerveja"}>
      <form onSubmit={submit} className="flex flex-col gap-4">
        <FieldGroup className="gap-3.5">
          <Field>
            <FieldLabel htmlFor="taste-date">Data</FieldLabel>
            <Input id="taste-date" type="date" value={f.tastedOn} onChange={(e) => set({ tastedOn: e.target.value })} />
          </Field>
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
            {scoreCriteria.map(({ key, label }) => (
              <Field key={key}>
                <FieldLabel htmlFor={`taste-${key}`}>{label}</FieldLabel>
                <Input id={`taste-${key}`} inputMode="decimal" placeholder="0 – 5" className="font-mono" value={f[key]} onChange={(e) => set({ [key]: e.target.value })} />
              </Field>
            ))}
            <Field>
              <FieldLabel htmlFor="taste-overall">Nota geral</FieldLabel>
              <Input
                id="taste-overall"
                inputMode="decimal"
                className="font-mono"
                value={f.overall}
                placeholder={report.overall === null ? "média" : fieldText(report.overall, 1)}
                onChange={(e) => set({ overall: e.target.value })}
              />
            </Field>
          </div>
          <Field>
            <FieldLabel htmlFor="taste-impressions">Impressões</FieldLabel>
            <Textarea id="taste-impressions" rows={3} value={f.impressions} onChange={(e) => set({ impressions: e.target.value })} />
          </Field>
          <Field>
            <FieldLabel htmlFor="taste-next">Na próxima vez</FieldLabel>
            <Textarea id="taste-next" rows={2} value={f.nextTime} onChange={(e) => set({ nextTime: e.target.value })} />
          </Field>
          {(invalid || failed) && <p role="alert" className="text-sm text-destructive">{invalid ?? "Não foi possível salvar a degustação."}</p>}
        </FieldGroup>
        <div className="flex items-center gap-2">
          {t && (
            <ConfirmDelete title="Remover a degustação?" description="As notas e as anotações serão apagadas. Isso não pode ser desfeito." confirm="Remover" busy={busy} onConfirm={onDelete}>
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
