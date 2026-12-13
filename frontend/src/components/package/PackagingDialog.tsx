import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import type { PackagingBody } from "../../api/client";
import type { PackagingReport } from "../../api/types";
import type { UnitSystem } from "../../lib/format";
import { today } from "../../lib/datetime";
import { fromApiVolume, toApiVolume, volumeUnit } from "../../lib/measure";
import { bottleUnit, fieldText, fromApiBottleSize, optionalNumber, toApiBottleSize } from "../../lib/packaging";
import { Dialog } from "../Dialog";
import { ConfirmDelete } from "../ferment/ConfirmDelete";
import { UnitField } from "./UnitField";

/** The packaging: its date, keg, bottles, losses and batch label. */
export function PackagingDialog({
  report,
  units,
  busy,
  failed,
  onSave,
  onDelete,
  onClose,
}: {
  report: PackagingReport;
  units: UnitSystem;
  busy: boolean;
  failed: boolean;
  /** The date is the batch's; the rest is the packaging step. */
  onSave: (packagedOn: string, body: PackagingBody) => void;
  onDelete: () => void;
  onClose: () => void;
}) {
  const p = report.packaging;
  const [f, setF] = useState(() => ({
    date: report.packaged_on ?? today(),
    keg: fieldText(p?.keg_volume_l == null ? null : fromApiVolume(p.keg_volume_l, units), 1),
    count: p?.bottle_count ? String(p.bottle_count) : "",
    size: fieldText(p?.bottle_size_l == null ? null : fromApiBottleSize(p.bottle_size_l, units), 1),
    losses: fieldText(p?.losses_l == null ? null : fromApiVolume(p.losses_l, units), 1),
    label: p?.label ?? "",
  }));
  const [invalid, setInvalid] = useState<string>();
  const set = (patch: Partial<typeof f>) => setF((prev) => ({ ...prev, ...patch }));

  const submit = (e: React.FormEvent) => {
    e.preventDefault();

    const keg = optionalNumber(f.keg);
    const size = optionalNumber(f.size);
    const losses = optionalNumber(f.losses);
    const count = f.count.trim() === "" ? 0 : Number(f.count);

    if (!f.date) {
      setInvalid("Informe a data do envase.");
      return;
    }

    if (!Number.isInteger(count) || count < 0 || [keg, size, losses].some((n) => n !== undefined && Number.isNaN(n))) {
      setInvalid("Use só números, e garrafas inteiras.");
      return;
    }

    if (count > 0 && size === undefined) {
      setInvalid("Informe o tamanho da garrafa.");
      return;
    }

    setInvalid(undefined);
    onSave(f.date, {
      keg_volume_l: keg === undefined ? undefined : toApiVolume(keg, units),
      bottle_count: count,
      bottle_size_l: size === undefined ? undefined : toApiBottleSize(size, units),
      losses_l: losses === undefined ? undefined : toApiVolume(losses, units),
      label: f.label.trim() || undefined,
    });
  };

  return (
    <Dialog open onClose={onClose} title={report.packaging ? "Editar envase" : "Envasar"}>
      <form onSubmit={submit} className="flex flex-col gap-4">
        <FieldGroup className="gap-3.5">
          <Field>
            <FieldLabel htmlFor="pack-date">Data do envase</FieldLabel>
            <Input id="pack-date" type="date" value={f.date} onChange={(e) => set({ date: e.target.value })} />
          </Field>
          <UnitField id="pack-keg" label="Barril (opcional)" unit={volumeUnit(units)} value={f.keg} onChange={(keg) => set({ keg })} />
          <div className="grid grid-cols-2 gap-3">
            <UnitField id="pack-count" label="Garrafas" unit="un" inputMode="numeric" value={f.count} onChange={(count) => set({ count })} />
            <UnitField id="pack-size" label="Tamanho" unit={bottleUnit(units)} value={f.size} onChange={(size) => set({ size })} />
          </div>
          <UnitField
            id="pack-losses"
            label="Perdas (vazio = calculado)"
            unit={volumeUnit(units)}
            value={f.losses}
            placeholder={report.losses_l === null ? undefined : fieldText(fromApiVolume(report.losses_l, units), 1)}
            onChange={(losses) => set({ losses })}
          />
          <Field>
            <FieldLabel htmlFor="pack-label">Etiqueta do lote</FieldLabel>
            <Input id="pack-label" value={f.label} placeholder="Ex.: PQ-07" className="font-mono" onChange={(e) => set({ label: e.target.value })} />
          </Field>
          {(invalid || failed) && <p role="alert" className="text-sm text-destructive">{invalid ?? "Não foi possível salvar o envase."}</p>}
        </FieldGroup>
        <div className="flex items-center gap-2">
          {report.packaging && (
            <ConfirmDelete title="Remover os dados do envase?" description="Barril, garrafas, perdas e etiqueta serão apagados; a data do envase permanece no lote." confirm="Remover" busy={busy} onConfirm={onDelete}>
              <Button type="button" variant="ghost" className="mr-auto text-destructive hover:text-destructive">Remover dados</Button>
            </ConfirmDelete>
          )}
          <Button type="button" variant="outline" className="ml-auto" onClick={onClose}>Cancelar</Button>
          <Button type="submit" disabled={busy}>Salvar</Button>
        </div>
      </form>
    </Dialog>
  );
}
